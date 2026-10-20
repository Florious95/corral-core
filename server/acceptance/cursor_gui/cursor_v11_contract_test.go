package cursor_gui_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"testing"
)

const (
	v11Profile   = "corral_common_v1_1"
	fixtureUUID  = "11111111-1111-4111-8111-111111111111"
	fixtureUUID2 = "22222222-2222-4222-8222-222222222222"
	fixtureRev   = "0000000000000001"
)

func serverRoot(t *testing.T) string {
	t.Helper()
	_, source, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller unavailable")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(source), "../.."))
}

func readServerFile(t *testing.T, relative string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(serverRoot(t), relative))
	if err != nil {
		t.Fatalf("read %s: %v", relative, err)
	}
	return data
}

func decodeJSONFile(t *testing.T, relative string) map[string]any {
	t.Helper()
	var value map[string]any
	if err := json.Unmarshal(readServerFile(t, relative), &value); err != nil {
		t.Fatalf("decode %s: %v", relative, err)
	}
	return value
}

func TestCursorV11FreezeManifestPreservesPublicV1Bytes(t *testing.T) {
	manifest := decodeJSONFile(t, "docs/schemas/1.1/v1-freeze-manifest.json")
	files, ok := manifest["files"].(map[string]any)
	if !ok || len(files) != 18 {
		t.Fatalf("freeze manifest files=%d, want 18", len(files))
	}
	paths := make([]string, 0, len(files))
	for path := range files {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	for _, relative := range paths {
		want, ok := files[relative].(string)
		if !ok || len(want) != sha256.Size*2 {
			t.Fatalf("manifest hash for %s is invalid", relative)
		}
		got := sha256.Sum256(readServerFile(t, "docs/"+relative))
		if actual := hex.EncodeToString(got[:]); actual != want {
			t.Fatalf("frozen v1 file changed: %s got=%s want=%s", relative, actual, want)
		}
	}
}

func TestCursorV11SchemaIDsAndPublicFixtureNotice(t *testing.T) {
	for _, name := range []string{"bootstrap", "common", "identity", "notification", "paging", "provider", "router", "surface", "terminal", "transport", "wire"} {
		relative := "docs/schemas/1.1/" + name + ".schema.json"
		schema := decodeJSONFile(t, relative)
		want := "https://corral.dev/contracts/v1.1/" + name + ".schema.json"
		if schema["$id"] != want {
			t.Fatalf("%s $id=%v, want %s", name, schema["$id"], want)
		}
	}
	fixtures := decodeJSONFile(t, "docs/schemas/1.1/fixtures.json")
	if notice, _ := fixtures["notice"].(string); notice == "" || !bytes.Contains([]byte(notice), []byte("not the Tester private blind-red suite")) {
		t.Fatal("public fixtures notice does not preserve the blind-test boundary")
	}
	items, ok := fixtures["fixtures"].([]any)
	if !ok || len(items) == 0 {
		t.Fatal("public 1.1 fixtures are empty")
	}
}

func TestCursorProfileCompatibility(t *testing.T) {
	valid := map[string]any{
		"profile":      v11Profile,
		"client_id":    fixtureUUID,
		"platform":     "desktop",
		"capabilities": []any{"provider_cursor_acp_v1", "questionnaire_v1", "thinking_v1", "provider_controls_v1"},
	}
	if err := validateProfileHello(valid); err != nil {
		t.Fatal(err)
	}
	mutations := []struct {
		name string
		edit func(map[string]any)
	}{
		{"wrong_profile", func(v map[string]any) { v["profile"] = "corral_common_v1" }},
		{"unknown_capability", func(v map[string]any) { v["capabilities"] = []any{"future_capability"} }},
		{"duplicate_capability", func(v map[string]any) { v["capabilities"] = []any{"thinking_v1", "thinking_v1"} }},
		{"missing_client_id", func(v map[string]any) { delete(v, "client_id") }},
		{"invalid_platform", func(v map[string]any) { v["platform"] = "linux" }},
	}
	for _, tc := range mutations {
		t.Run(tc.name, func(t *testing.T) {
			candidate := cloneObject(t, valid)
			tc.edit(candidate)
			if err := validateProfileHello(candidate); err == nil {
				t.Fatalf("mutation %s was accepted", tc.name)
			}
		})
	}
}

func validateProfileHello(value map[string]any) error {
	if value["profile"] != v11Profile {
		return fmt.Errorf("profile is not corral_common_v1_1")
	}
	if !isUUID(value["client_id"]) {
		return fmt.Errorf("client_id is not UUID v4")
	}
	platform, _ := value["platform"].(string)
	if platform != "android" && platform != "ios" && platform != "desktop" {
		return fmt.Errorf("unsupported platform %q", platform)
	}
	known := map[string]bool{
		"control_plane_v1": true, "host_identity_v2": true, "path_migration_v1": true,
		"conversation_window_v1": true, "provider_spi_v1": true, "rich_surface_v1": true,
		"terminal_stream_v2": true, "notifications_resume_v1": true, "session_management_v1": true,
		"push_apns_v1": true, "push_fcm_v1": true, "desktop_toast_v1": true,
		"provider_cursor_acp_v1": true, "questionnaire_v1": true, "thinking_v1": true,
		"provider_controls_v1": true,
	}
	caps, ok := value["capabilities"].([]any)
	if !ok || len(caps) == 0 || len(caps) > 16 {
		return fmt.Errorf("capabilities is outside 1..16")
	}
	seen := map[string]bool{}
	for _, raw := range caps {
		capability, ok := raw.(string)
		if !ok || !known[capability] || seen[capability] {
			return fmt.Errorf("capability is unknown or duplicated: %v", raw)
		}
		seen[capability] = true
	}
	return nil
}

func TestQuestionnaireLifecycleAndAnswerBoundaries(t *testing.T) {
	pending := questionnaireBody("pending")
	if err := validateQuestionnaireBody(pending); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		edit func(map[string]any)
	}{
		{"duplicate_question", func(v map[string]any) { v["questions"].([]any)[1] = v["questions"].([]any)[0] }},
		{"pending_has_answer", func(v map[string]any) {
			v["answers"] = []any{map[string]any{"question_id": "region", "option_ids": []any{"east"}}}
		}},
		{"pending_native_delivery_sent", func(v map[string]any) { v["native_delivery"] = "pending" }},
		{"skip_has_answer", func(v map[string]any) {
			v["state"] = "skipped"
			v["resolved_at"] = "2026-10-20T12:00:00.000Z"
			v["resolution"] = "user_skip"
			v["answers"] = []any{map[string]any{"question_id": "region", "option_ids": []any{"east"}}}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			candidate := cloneObject(t, pending)
			tc.edit(candidate)
			if err := validateQuestionnaireBody(candidate); err == nil {
				t.Fatalf("invalid questionnaire mutation %s was accepted", tc.name)
			}
		})
	}

	answered := questionnaireBody("answered")
	answered["resolved_at"] = "2026-10-20T12:00:00.000Z"
	answered["resolution"] = "user_answer"
	answered["answers"] = []any{
		map[string]any{"question_id": "region", "option_ids": []any{"east"}},
		map[string]any{"question_id": "checks", "option_ids": []any{"unit", "e2e"}},
	}
	if err := validateQuestionnaireBody(answered); err != nil {
		t.Fatal(err)
	}
	for name, edit := range map[string]func(map[string]any){
		"unknown_option": func(v map[string]any) { v["answers"].([]any)[0].(map[string]any)["option_ids"] = []any{"west"} },
		"required_missing": func(v map[string]any) {
			v["answers"] = []any{map[string]any{"question_id": "checks", "option_ids": []any{"unit"}}}
		},
		"multiple_on_single": func(v map[string]any) {
			v["answers"].([]any)[0].(map[string]any)["option_ids"] = []any{"east", "south"}
		},
		"skip_with_answers": func(v map[string]any) { v["state"] = "skipped"; v["resolution"] = "user_skip" },
	} {
		t.Run(name, func(t *testing.T) {
			candidate := cloneObject(t, answered)
			edit(candidate)
			if err := validateQuestionnaireBody(candidate); err == nil {
				t.Fatalf("invalid answer mutation %s was accepted", name)
			}
		})
	}
}

func questionnaireBody(state string) map[string]any {
	body := map[string]any{
		"questionnaire_id": fixtureUUID,
		"instance_id":      fixtureUUID2,
		"turn_id":          fixtureUUID,
		"intro":            "Choose the requested options",
		"questions": []any{
			map[string]any{"question_id": "region", "prompt": "Region", "options": []any{map[string]any{"option_id": "east", "label": "East"}, map[string]any{"option_id": "south", "label": "South"}}, "allow_multiple": false, "required": true},
			map[string]any{"question_id": "checks", "prompt": "Checks", "options": []any{map[string]any{"option_id": "unit", "label": "Unit"}, map[string]any{"option_id": "e2e", "label": "E2E"}}, "allow_multiple": true, "required": false},
		},
		"state":           state,
		"native_delivery": "not_sent",
		"expires_at":      "2026-10-20T12:00:00.000Z",
		"resolved_at":     nil,
		"answers":         []any{},
		"resolution":      nil,
	}
	return body
}

func validateQuestionnaireBody(body map[string]any) error {
	questions, ok := body["questions"].([]any)
	if !ok || len(questions) == 0 || len(questions) > 16 {
		return fmt.Errorf("questions outside 1..16")
	}
	questionOptions := map[string]map[string]bool{}
	questionRequired := map[string]bool{}
	questionMulti := map[string]bool{}
	for _, raw := range questions {
		q, ok := raw.(map[string]any)
		if !ok {
			return fmt.Errorf("question is not object")
		}
		id, _ := q["question_id"].(string)
		if id == "" || questionOptions[id] != nil {
			return fmt.Errorf("question id missing or duplicated")
		}
		options, ok := q["options"].([]any)
		if !ok || len(options) == 0 {
			return fmt.Errorf("question %s has no options", id)
		}
		questionOptions[id] = map[string]bool{}
		for _, optionRaw := range options {
			option := optionRaw.(map[string]any)
			optionID, _ := option["option_id"].(string)
			if optionID == "" || questionOptions[id][optionID] {
				return fmt.Errorf("option missing or duplicated")
			}
			questionOptions[id][optionID] = true
		}
		questionRequired[id], _ = q["required"].(bool)
		questionMulti[id], _ = q["allow_multiple"].(bool)
	}
	state, _ := body["state"].(string)
	answers, ok := body["answers"].([]any)
	if !ok {
		return fmt.Errorf("answers missing")
	}
	if state == "pending" {
		if len(answers) != 0 || body["native_delivery"] != "not_sent" || body["resolved_at"] != nil || body["resolution"] != nil {
			return fmt.Errorf("pending questionnaire has resolution/answers")
		}
		return nil
	}
	if state != "answered" && state != "skipped" && state != "cancelled" && state != "expired" {
		return fmt.Errorf("invalid state")
	}
	if body["resolved_at"] == nil || body["resolution"] == nil {
		return fmt.Errorf("resolved questionnaire missing resolution")
	}
	if state == "skipped" || state == "cancelled" || state == "expired" {
		if len(answers) != 0 {
			return fmt.Errorf("non-answer terminal state carries answers")
		}
		return nil
	}
	seen := map[string]bool{}
	for _, answerRaw := range answers {
		answer := answerRaw.(map[string]any)
		questionID, _ := answer["question_id"].(string)
		if seen[questionID] || questionOptions[questionID] == nil {
			return fmt.Errorf("unknown or repeated answer question")
		}
		seen[questionID] = true
		optionIDs, ok := answer["option_ids"].([]any)
		if !ok || (!questionMulti[questionID] && len(optionIDs) > 1) {
			return fmt.Errorf("answer cardinality invalid")
		}
		for _, optionRaw := range optionIDs {
			optionID, _ := optionRaw.(string)
			if !questionOptions[questionID][optionID] {
				return fmt.Errorf("unknown option")
			}
		}
	}
	for questionID, required := range questionRequired {
		if required && !seen[questionID] {
			return fmt.Errorf("required question unanswered")
		}
	}
	return nil
}

func TestQuestionnaireDecisionAnswerBoundaries(t *testing.T) {
	validAnswer := map[string]any{
		"operation_id":         fixtureUUID,
		"session_id":           fixtureUUID,
		"questionnaire_id":     fixtureUUID,
		"expected_instance_id": fixtureUUID2,
		"expected_revision":    fixtureRev,
		"decision":             "answer",
		"answers":              []any{map[string]any{"question_id": "region", "option_ids": []any{"east"}}},
	}
	if err := validateQuestionnaireDecision(validAnswer); err != nil {
		t.Fatal(err)
	}
	for name, edit := range map[string]func(map[string]any){
		"answer_without_answers": func(v map[string]any) { delete(v, "answers") },
		"skip_with_answers":      func(v map[string]any) { v["decision"] = "skip" },
		"cancel_with_answers":    func(v map[string]any) { v["decision"] = "cancel" },
		"wrong_instance":         func(v map[string]any) { v["expected_instance_id"] = fixtureUUID },
		"wrong_revision":         func(v map[string]any) { v["expected_revision"] = "0000000000000002" },
	} {
		t.Run(name, func(t *testing.T) {
			candidate := cloneObject(t, validAnswer)
			edit(candidate)
			if err := validateQuestionnaireDecision(candidate); err == nil {
				t.Fatalf("invalid decision mutation %s was accepted", name)
			}
		})
	}
}

func validateQuestionnaireDecision(value map[string]any) error {
	for _, key := range []string{"operation_id", "session_id", "questionnaire_id", "expected_instance_id"} {
		if !isUUID(value[key]) {
			return fmt.Errorf("decision %s identity invalid", key)
		}
	}
	if value["expected_instance_id"] != fixtureUUID2 || value["expected_revision"] != fixtureRev {
		return fmt.Errorf("decision instance/revision mismatch")
	}
	decision, _ := value["decision"].(string)
	answers, hasAnswers := value["answers"]
	if decision == "answer" && !hasAnswers {
		return fmt.Errorf("answer decision has no answers")
	}
	if (decision == "skip" || decision == "cancel") && hasAnswers {
		return fmt.Errorf("non-answer decision carries answers")
	}
	if decision != "answer" && decision != "skip" && decision != "cancel" {
		return fmt.Errorf("unknown questionnaire decision")
	}
	if hasAnswers {
		if list, ok := answers.([]any); !ok || len(list) == 0 {
			return fmt.Errorf("answer decision has empty answers")
		}
	}
	return nil
}

func TestThinkingLifecycleBoundaries(t *testing.T) {
	valid := map[string]any{"source": "provider_public", "state": "streaming", "text_preview": "public", "preview_complete": false, "started_at": "2026-10-20T12:00:00.000Z", "ended_at": nil, "end_reason": nil, "public_event": true}
	if err := validateThinking(valid); err != nil {
		t.Fatal(err)
	}
	for name, edit := range map[string]func(map[string]any){
		"without_public_event":     func(v map[string]any) { v["public_event"] = false },
		"streaming_ended":          func(v map[string]any) { v["ended_at"] = "2026-10-20T12:00:01.000Z" },
		"completed_without_reason": func(v map[string]any) { v["state"] = "completed"; v["ended_at"] = "2026-10-20T12:00:01.000Z" },
		"wrong_interrupted_reason": func(v map[string]any) {
			v["state"] = "interrupted"
			v["ended_at"] = "2026-10-20T12:00:01.000Z"
			v["end_reason"] = "turn_finished"
		},
		"private_source": func(v map[string]any) { v["source"] = "provider_private" },
	} {
		t.Run(name, func(t *testing.T) {
			candidate := cloneObject(t, valid)
			edit(candidate)
			if err := validateThinking(candidate); err == nil {
				t.Fatalf("thinking mutation %s was accepted", name)
			}
		})
	}
	for _, reason := range []string{"transport_lost", "instance_replaced", "timeout"} {
		card := cloneObject(t, valid)
		card["state"] = "interrupted"
		card["ended_at"] = "2026-10-20T12:00:01.000Z"
		card["end_reason"] = reason
		if err := validateThinking(card); err != nil {
			t.Fatalf("interrupted reason %s: %v", reason, err)
		}
	}
}

func validateThinking(value map[string]any) error {
	if value["public_event"] != true || value["source"] != "provider_public" || value["text_preview"] == "" {
		return fmt.Errorf("thinking card lacks public event/source/text")
	}
	state, _ := value["state"].(string)
	ended, endedOK := value["ended_at"].(string)
	reason, reasonOK := value["end_reason"].(string)
	if state == "streaming" {
		if endedOK || reasonOK {
			return fmt.Errorf("streaming thinking is already ended")
		}
		return nil
	}
	if !endedOK || !reasonOK || ended == "" || reason == "" {
		return fmt.Errorf("terminal thinking lacks end data")
	}
	switch state {
	case "completed":
		if reason != "text_boundary" && reason != "tool_boundary" && reason != "turn_finished" {
			return fmt.Errorf("completed reason invalid")
		}
	case "cancelled":
		if reason != "user_cancel" {
			return fmt.Errorf("cancelled reason invalid")
		}
	case "interrupted":
		if reason != "transport_lost" && reason != "instance_replaced" && reason != "timeout" {
			return fmt.Errorf("interrupted reason invalid")
		}
	case "failed":
		if reason != "native_error" {
			return fmt.Errorf("failed reason invalid")
		}
	default:
		return fmt.Errorf("unknown thinking state")
	}
	return nil
}

func TestProviderControlsIdentityAndActionBoundaries(t *testing.T) {
	controls := map[string]any{"session_id": fixtureUUID, "instance_id": fixtureUUID2, "revision": fixtureRev, "modes": []any{map[string]any{"mode_id": "agent", "name": "Agent", "description": "default"}}, "current_mode_id": "agent", "config_options": []any{}}
	if err := validateControls(controls); err != nil {
		t.Fatal(err)
	}
	command := map[string]any{"session_id": fixtureUUID, "expected_instance_id": fixtureUUID2, "expected_revision": fixtureRev, "action": "set_execution_mode", "arguments": map[string]any{"kind": "set_execution_mode", "mode_id": "agent", "mode_revision": fixtureRev}}
	if err := validateControlCommand(command, controls); err != nil {
		t.Fatal(err)
	}
	for name, edit := range map[string]func(map[string]any){
		"wrong_instance":   func(v map[string]any) { v["expected_instance_id"] = fixtureUUID },
		"wrong_revision":   func(v map[string]any) { v["expected_revision"] = "0000000000000002" },
		"tui_private_mode": func(v map[string]any) { v["arguments"].(map[string]any)["mode_id"] = "tui" },
		"unknown_action":   func(v map[string]any) { v["action"] = "approve_everything" },
	} {
		t.Run(name, func(t *testing.T) {
			candidate := cloneObject(t, command)
			edit(candidate)
			if err := validateControlCommand(candidate, controls); err == nil {
				t.Fatalf("control mutation %s was accepted", name)
			}
		})
	}
}

func validateControls(value map[string]any) error {
	if !isUUID(value["session_id"]) || !isUUID(value["instance_id"]) || value["revision"] != fixtureRev {
		return fmt.Errorf("control snapshot identity invalid")
	}
	return nil
}

func validateControlCommand(value, controls map[string]any) error {
	if value["session_id"] != controls["session_id"] || value["expected_instance_id"] != controls["instance_id"] || value["expected_revision"] != controls["revision"] {
		return fmt.Errorf("control command identity/CAS mismatch")
	}
	if value["action"] != "mode_switch" && value["action"] != "set_execution_mode" && value["action"] != "set_config_option" {
		return fmt.Errorf("control action not public")
	}
	args, _ := value["arguments"].(map[string]any)
	if args == nil || args["kind"] != "set_execution_mode" || args["mode_id"] != "agent" || args["mode_revision"] != controls["revision"] {
		return fmt.Errorf("control arguments are not a current advertised mode")
	}
	return nil
}

func cloneObject(t *testing.T, input map[string]any) map[string]any {
	t.Helper()
	data, err := json.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}
	var clone map[string]any
	if err := json.Unmarshal(data, &clone); err != nil {
		t.Fatal(err)
	}
	return clone
}

func isUUID(value any) bool {
	s, ok := value.(string)
	if !ok || len(s) != 36 || s[8] != '-' || s[13] != '-' || s[18] != '-' || s[23] != '-' || s[14] != '4' {
		return false
	}
	return true
}
