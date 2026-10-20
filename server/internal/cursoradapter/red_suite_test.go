//go:build legacy_cursor_red

// Package cursoradapter contains independent, black-box contract tests for the
// Cursor ACP adapter.  There is intentionally no production adapter in this
// package: the candidate is supplied as a fixture-only subprocess so this
// suite cannot accidentally call a real Cursor/LLM process.
package cursoradapter

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"
)

//go:embed testdata/*.json
var testFixtures embed.FS

var (
	uuidV4    = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	hex64     = regexp.MustCompile(`^[0-9a-f]{16}$`)
	timestamp = regexp.MustCompile(`^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d\.\d{3}Z$`)
)

type candidateRequest struct {
	Operation string          `json:"operation"`
	Request   json.RawMessage `json:"request,omitempty"`
	Payload   string          `json:"payload,omitempty"`
	Scenario  string          `json:"scenario,omitempty"`
}

type candidateResponse struct {
	Response  json.RawMessage   `json:"response,omitempty"`
	Cards     []json.RawMessage `json:"cards,omitempty"`
	Payload   string            `json:"payload,omitempty"`
	Bytes     int               `json:"bytes,omitempty"`
	Echo      bool              `json:"echo,omitempty"`
	Truncated bool              `json:"truncated,omitempty"`
	Transport string            `json:"transport,omitempty"`
	State     string            `json:"state,omitempty"`
	Reason    string            `json:"reason,omitempty"`
	Cleanup   map[string]any    `json:"cleanup,omitempty"`
}

// runCandidate is the only implementation boundary in this suite.  The
// command receives one JSON envelope and must emit one JSON envelope.  A
// missing command is a deliberate red result, not a skip: the baseline has no
// Cursor adapter and must prove that before a change can be accepted.
func runCandidate(t *testing.T, in candidateRequest) candidateResponse {
	t.Helper()
	command := strings.Fields(strings.TrimSpace(os.Getenv("CURSOR_GUI_ADAPTER_TEST_CMD")))
	if len(command) == 0 {
		t.Fatal("RED: CURSOR_GUI_ADAPTER_TEST_CMD is unset; no fixture-only Cursor adapter is wired")
	}
	// A real provider executable is never an acceptable test candidate. The
	// adapter must be exercised through a local fixture/mock process only.
	switch filepath.Base(command[0]) {
	case "agent", "cursor-agent", "pi", "codex", "claude":
		t.Fatalf("real provider executable %q is forbidden; use a fixture-only candidate", command[0])
	}
	input, err := json.Marshal(in)
	if err != nil {
		t.Fatalf("marshal candidate input: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, command[0], command[1:]...)
	// Do not pass the caller's provider credentials into a test subprocess.
	// A fixture candidate needs only a basic runtime environment; this makes
	// accidental network/model use fail closed instead of relying on a flag.
	cmd.Env = []string{
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + os.Getenv("HOME"),
		"TMPDIR=" + os.Getenv("TMPDIR"),
		"LANG=C",
		"CORRAL_CURSOR_ADAPTER_FIXTURE_ONLY=1",
		"CORRAL_CURSOR_ADAPTER_NO_MODEL=1",
	}
	cmd.Stdin = bytes.NewReader(append(input, '\n'))
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("candidate %q failed: %v; stderr=%q; stdout=%q", command[0], err, stderr.String(), stdout.String())
	}
	dec := json.NewDecoder(&stdout)
	var out candidateResponse
	if err := dec.Decode(&out); err != nil {
		t.Fatalf("candidate did not emit one JSON response: %v; stdout=%q", err, stdout.String())
	}
	var extra any
	if err := dec.Decode(&extra); err == nil {
		t.Fatal("candidate emitted more than one JSON response")
	}
	return out
}

func fixture(t *testing.T, name string, dst any) {
	t.Helper()
	b, err := testFixtures.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	if err := json.Unmarshal(b, dst); err != nil {
		t.Fatalf("decode fixture %s: %v", name, err)
	}
}

func requestValue(t *testing.T, v any) json.RawMessage {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}
	return b
}

func object(t *testing.T, raw json.RawMessage, label string) map[string]any {
	t.Helper()
	var v map[string]any
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("%s is not an object: %v", label, err)
	}
	return v
}

func stringField(t *testing.T, m map[string]any, key, label string) string {
	t.Helper()
	v, ok := m[key].(string)
	if !ok {
		t.Fatalf("%s.%s is not a string", label, key)
	}
	return v
}

func safeRelativePath(path string) bool {
	if path == "" || strings.HasPrefix(path, "/") || (len(path) >= 2 && path[1] == ':') || strings.Contains(path, "\\") {
		return false
	}
	for _, r := range path {
		if r < 0x20 {
			return false
		}
	}
	for _, component := range strings.Split(path, "/") {
		if component == "" || component == "." || component == ".." {
			return false
		}
	}
	return true
}

func boolField(t *testing.T, m map[string]any, key, label string) bool {
	t.Helper()
	v, ok := m[key].(bool)
	if !ok {
		t.Fatalf("%s.%s is not a boolean", label, key)
	}
	return v
}

func numberField(t *testing.T, m map[string]any, key, label string) int {
	t.Helper()
	v, ok := m[key].(float64)
	if !ok {
		t.Fatalf("%s.%s is not a number", label, key)
	}
	return int(v)
}

func assertJSONRPCInitializeRequest(t *testing.T, raw json.RawMessage) {
	t.Helper()
	request := object(t, raw, "initialize request")
	if stringField(t, request, "jsonrpc", "initialize request") != "2.0" {
		t.Fatal("initialize request jsonrpc is not 2.0")
	}
	if numberField(t, request, "id", "initialize request") != 1 {
		t.Fatal("initialize request id is not 1")
	}
	if stringField(t, request, "method", "initialize request") != "initialize" {
		t.Fatal("initialize request method is not initialize")
	}
	params, ok := request["params"].(map[string]any)
	if !ok {
		t.Fatal("initialize request has no params object")
	}
	if numberField(t, params, "protocolVersion", "initialize params") != 1 {
		t.Fatal("initialize request protocolVersion is not 1")
	}
	caps, ok := params["clientCapabilities"].(map[string]any)
	if !ok {
		t.Fatal("initialize request has no clientCapabilities object")
	}
	fs, ok := caps["fs"].(map[string]any)
	if !ok || boolField(t, fs, "readTextFile", "initialize fs") || boolField(t, fs, "writeTextFile", "initialize fs") {
		t.Fatal("initialize request unexpectedly grants filesystem access")
	}
	if terminal, ok := caps["terminal"].(bool); !ok || terminal {
		t.Fatal("initialize request unexpectedly grants terminal access")
	}
	clientInfo, ok := params["clientInfo"].(map[string]any)
	if !ok || len(stringField(t, clientInfo, "name", "initialize clientInfo")) == 0 || len(stringField(t, clientInfo, "version", "initialize clientInfo")) == 0 {
		t.Fatal("initialize request clientInfo is incomplete")
	}
}

func assertJSONRPCResponse(t *testing.T, raw json.RawMessage) map[string]any {
	t.Helper()
	m := object(t, raw, "initialize response")
	if stringField(t, m, "jsonrpc", "initialize response") != "2.0" {
		t.Fatalf("initialize response jsonrpc is not 2.0")
	}
	if numberField(t, m, "id", "initialize response") != 1 {
		t.Fatalf("initialize response id is not 1")
	}
	if _, ok := m["error"]; ok {
		t.Fatalf("initialize unexpectedly returned error: %s", raw)
	}
	result, ok := m["result"].(map[string]any)
	if !ok {
		t.Fatal("initialize response has no result object")
	}
	if numberField(t, result, "protocolVersion", "initialize result") != 1 {
		t.Fatalf("ACP protocolVersion is not 1")
	}
	for _, key := range []string{"agentCapabilities", "authMethods"} {
		if _, ok := result[key]; !ok {
			t.Fatalf("initialize result missing %s", key)
		}
	}
	return m
}

func assertCardCommon(t *testing.T, raw json.RawMessage, wantType string) map[string]any {
	t.Helper()
	card := object(t, raw, wantType)
	for _, key := range []string{"schema_version", "card_id", "session_id", "locator", "revision", "summary", "raw_resource", "type", "body"} {
		if _, ok := card[key]; !ok {
			t.Fatalf("%s missing common field %q", wantType, key)
		}
	}
	if numberField(t, card, "schema_version", wantType) != 1 {
		t.Fatalf("%s schema_version is not 1", wantType)
	}
	if got := stringField(t, card, "type", wantType); got != wantType {
		t.Fatalf("card type = %q, want %q", got, wantType)
	}
	for _, key := range []string{"card_id", "session_id"} {
		if !uuidV4.MatchString(stringField(t, card, key, wantType)) {
			t.Fatalf("%s.%s is not a UUID v4", wantType, key)
		}
	}
	for _, key := range []string{"locator", "revision"} {
		if !hex64.MatchString(stringField(t, card, key, wantType)) {
			t.Fatalf("%s.%s is not a lowercase Hex64", wantType, key)
		}
	}
	if len(stringField(t, card, "summary", wantType)) > 256 {
		t.Fatalf("%s summary exceeds 256 characters", wantType)
	}
	return card
}

func assertToolCard(t *testing.T, raw json.RawMessage, native, wantStatus string) {
	t.Helper()
	card := assertCardCommon(t, raw, "ToolExecutionCard")
	body, ok := card["body"].(map[string]any)
	if !ok {
		t.Fatal("ToolExecutionCard.body is not an object")
	}
	for _, key := range []string{"tool_name", "execution_id", "status", "input_preview", "output_preview", "resources", "exit_code", "started_at", "finished_at"} {
		if _, ok := body[key]; !ok {
			t.Fatalf("ToolExecutionCard.body missing %q", key)
		}
	}
	if got := stringField(t, body, "tool_name", "ToolExecutionCard.body"); got != native {
		t.Fatalf("tool_name = %q, want %q", got, native)
	}
	if got := stringField(t, body, "status", "ToolExecutionCard.body"); got != wantStatus {
		t.Fatalf("status for %s = %q, want %q", native, got, wantStatus)
	}
	if len(stringField(t, body, "execution_id", "ToolExecutionCard.body")) == 0 {
		t.Fatal("execution_id is empty")
	}
	for _, key := range []string{"input_preview", "output_preview"} {
		if len(stringField(t, body, key, "ToolExecutionCard.body")) > 2048 {
			t.Fatalf("%s exceeds preview budget", key)
		}
	}
	if (wantStatus == "queued" || wantStatus == "running") && body["exit_code"] != nil {
		t.Fatalf("%s exit_code must be null while %s", native, wantStatus)
	}
	started, startedOK := body["started_at"].(string)
	finished, finishedOK := body["finished_at"].(string)
	if startedOK && finishedOK {
		st, err1 := time.Parse(time.RFC3339Nano, started)
		ft, err2 := time.Parse(time.RFC3339Nano, finished)
		if err1 != nil || err2 != nil || ft.Before(st) {
			t.Fatalf("invalid tool interval started_at=%q finished_at=%q", started, finished)
		}
	}
}

func assertDiffCard(t *testing.T, raw json.RawMessage, expected map[string]any) {
	t.Helper()
	card := assertCardCommon(t, raw, "FileDiffCard")
	body, ok := card["body"].(map[string]any)
	if !ok {
		t.Fatal("FileDiffCard.body is not an object")
	}
	files, ok := body["files"].([]any)
	if !ok || len(files) != 1 {
		t.Fatalf("FileDiffCard.files = %v, want one file", body["files"])
	}
	file := files[0].(map[string]any)
	if got := stringField(t, file, "path", "FileDiffCard.file"); got != expected["path"] {
		t.Fatalf("diff path = %q, want %q", got, expected["path"])
	}
	if got := stringField(t, file, "status", "FileDiffCard.file"); got != expected["status"] {
		t.Fatalf("diff status = %q, want %q", got, expected["status"])
	}
	if !safeRelativePath(stringField(t, file, "path", "FileDiffCard.file")) {
		t.Fatal("diff path escapes the project root")
	}
	hunks := file["hunks"].([]any)
	if len(hunks) == 0 {
		t.Fatal("FileDiffCard has no hunks")
	}
	for _, h := range hunks {
		thunk := h.(map[string]any)
		lines := thunk["lines"].([]any)
		oldCount, newCount := 0, 0
		for _, line := range lines {
			kind := stringField(t, line.(map[string]any), "kind", "diff line")
			switch kind {
			case "context":
				oldCount++
				newCount++
			case "remove":
				oldCount++
			case "add":
				newCount++
			default:
				t.Fatalf("unknown diff line kind %q", kind)
			}
		}
		if oldCount != numberField(t, thunk, "old_lines", "diff hunk") || newCount != numberField(t, thunk, "new_lines", "diff hunk") {
			t.Fatalf("diff hunk line counts = %d/%d, want %d/%d", oldCount, newCount, numberField(t, thunk, "old_lines", "diff hunk"), numberField(t, thunk, "new_lines", "diff hunk"))
		}
	}
	if boolField(t, body, "truncated", "FileDiffCard.body") {
		if body["diff_resource"] == nil {
			t.Fatal("truncated diff has no diff_resource")
		}
	}
}

func assertApprovalCard(t *testing.T, raw json.RawMessage, approval map[string]any) {
	t.Helper()
	card := assertCardCommon(t, raw, "ApprovalDialog")
	body := card["body"].(map[string]any)
	if got := stringField(t, body, "approval_id", "ApprovalDialog.body"); got != approval["approvalId"] {
		t.Fatalf("approval_id = %q, want %q", got, approval["approvalId"])
	}
	if got := stringField(t, body, "scope_text", "ApprovalDialog.body"); got != approval["scopeText"] {
		t.Fatalf("scope_text = %q, want fixture scope", got)
	}
	choices := body["choices"].([]any)
	if len(choices) != 2 {
		t.Fatalf("approval choices = %v, want exactly two", choices)
	}
	seen := map[string]bool{}
	for _, choice := range choices {
		v, ok := choice.(string)
		if !ok || (v != "allow_once" && v != "deny") || seen[v] {
			t.Fatalf("approval choices must be unique allow_once/deny, got %v", choices)
		}
		seen[v] = true
	}
	if stringField(t, body, "state", "ApprovalDialog.body") != "pending" {
		t.Fatal("new approval is not pending")
	}
	if !timestamp.MatchString(stringField(t, body, "expires_at", "ApprovalDialog.body")) {
		t.Fatal("approval expires_at is not a contract timestamp")
	}
}

func assertQuestionnaireCard(t *testing.T, raw json.RawMessage, fixture map[string]any) {
	t.Helper()
	card := assertCardCommon(t, raw, "QuestionnaireCard")
	body := card["body"].(map[string]any)
	questions, ok := body["questions"].([]any)
	if !ok || len(questions) != 2 {
		t.Fatalf("QuestionnaireCard.questions = %v, want two questions", body["questions"])
	}
	seenQuestions := map[string]bool{}
	for _, item := range questions {
		q := item.(map[string]any)
		id := stringField(t, q, "id", "QuestionnaireCard.question")
		if seenQuestions[id] {
			t.Fatalf("duplicate questionnaire id %q", id)
		}
		seenQuestions[id] = true
		if len(stringField(t, q, "prompt", "QuestionnaireCard.question")) == 0 {
			t.Fatal("question prompt is empty")
		}
		options, ok := q["options"].([]any)
		if !ok || len(options) < 2 {
			t.Fatal("question has fewer than two options")
		}
		seenOptions := map[string]bool{}
		for _, item := range options {
			o := item.(map[string]any)
			oid := stringField(t, o, "id", "QuestionnaireCard.option")
			if seenOptions[oid] {
				t.Fatalf("duplicate option id %q", oid)
			}
			seenOptions[oid] = true
			if len(stringField(t, o, "label", "QuestionnaireCard.option")) == 0 {
				t.Fatal("question option label is empty")
			}
		}
	}
	want := fixture["questions"].([]any)
	if len(want) != len(questions) {
		t.Fatalf("questionnaire lost questions: got %d want %d", len(questions), len(want))
	}
}

func assertFallbackCard(t *testing.T, raw json.RawMessage, label string) {
	t.Helper()
	card := assertCardCommon(t, raw, "FallbackRawCard")
	body := card["body"].(map[string]any)
	if len(stringField(t, body, "provider_type", "FallbackRawCard.body")) == 0 {
		t.Fatalf("%s fallback provider_type is empty", label)
	}
	reason := stringField(t, body, "reason", "FallbackRawCard.body")
	if reason != "unsupported" && reason != "invalid" && reason != "oversized" && reason != "capability_unavailable" {
		t.Fatalf("%s fallback reason %q is not contract-valid", label, reason)
	}
	if len(stringField(t, body, "text_preview", "FallbackRawCard.body")) == 0 {
		t.Fatalf("%s fallback silently dropped its text preview", label)
	}
}

func TestACPInitializeIsBidirectionalJSONRPCV1(t *testing.T) {
	var f map[string]any
	fixture(t, "interactions.json", &f)
	request := requestValue(t, f["initialize_request"])
	assertJSONRPCInitializeRequest(t, request)
	out := runCandidate(t, candidateRequest{Operation: "acp_initialize", Request: request})
	assertJSONRPCResponse(t, out.Response)
}

func TestACPNoEchoPipePanePreservesSingleLongMessage(t *testing.T) {
	const payloadSize = 9001 // deliberately greater than the historical 8 KiB pipe bug
	payload := strings.Repeat("x", payloadSize)
	out := runCandidate(t, candidateRequest{Operation: "acp_raw_pipe", Payload: payload})
	if out.Transport != "tmux-raw-pipe-pane" {
		t.Fatalf("transport = %q, want tmux-raw-pipe-pane", out.Transport)
	}
	if out.Echo {
		t.Fatal("raw/no-echo transport echoed input")
	}
	if out.Truncated {
		t.Fatal("single >8KiB ACP message was truncated")
	}
	if out.Bytes != payloadSize {
		t.Fatalf("round-trip byte count = %d, want %d", out.Bytes, payloadSize)
	}
	if out.Payload != payload {
		t.Fatalf("round-trip payload changed (got %d bytes, want %d)", len(out.Payload), payloadSize)
	}
}

func TestACPExitHeartbeatAndDisconnectCleanUp(t *testing.T) {
	want := map[string]string{
		"unexpected_exit":   "exited",
		"heartbeat_timeout": "transport_lost",
		"disconnect":        "transport_lost",
	}
	for scenario, reason := range want {
		t.Run(scenario, func(t *testing.T) {
			out := runCandidate(t, candidateRequest{Operation: "acp_lifecycle", Scenario: scenario})
			if out.State != "Terminated" || out.Reason != reason {
				t.Fatalf("lifecycle = %s/%s, want Terminated/%s", out.State, out.Reason, reason)
			}
			for _, key := range []string{"stdin_closed", "stdout_closed", "stderr_closed", "pipe_closed"} {
				if !boolField(t, out.Cleanup, key, "cleanup") {
					t.Errorf("cleanup.%s = false", key)
				}
			}
			if numberField(t, out.Cleanup, "active_resources", "cleanup") != 0 {
				t.Errorf("cleanup.active_resources != 0: %v", out.Cleanup["active_resources"])
			}
		})
	}
}

type toolOutputFixture struct {
	NativeTool string `json:"native_tool"`
	Status     string `json:"status"`
	Output     string `json:"output"`
}

func TestAll34CursorToolOutputsBecomeAccurateToolExecutionCards(t *testing.T) {
	var cases []toolOutputFixture
	fixture(t, "tool_outputs.json", &cases)
	if len(cases) != 34 {
		t.Fatalf("native tool fixture has %d cases, want exactly 34", len(cases))
	}
	seen := map[string]bool{}
	for _, tc := range cases {
		t.Run(tc.NativeTool, func(t *testing.T) {
			if seen[tc.NativeTool] {
				t.Fatalf("duplicate native tool fixture %q", tc.NativeTool)
			}
			seen[tc.NativeTool] = true
			request := requestValue(t, map[string]any{
				"native_tool": tc.NativeTool,
				"status":      tc.Status,
				"output":      tc.Output,
				"input":       map[string]any{"fixture_only": true},
			})
			out := runCandidate(t, candidateRequest{Operation: "map_tool_output", Request: request})
			if len(out.Cards) != 1 {
				t.Fatalf("%s produced %d cards, want exactly 1", tc.NativeTool, len(out.Cards))
			}
			assertToolCard(t, out.Cards[0], tc.NativeTool, tc.Status)
		})
	}
	if len(seen) != 34 {
		t.Fatalf("only %d distinct native tools were exercised", len(seen))
	}
}

func TestUnifiedDiffBecomesSafeFileDiffCard(t *testing.T) {
	var f struct {
		NativeTool string         `json:"native_tool"`
		Event      map[string]any `json:"event"`
		Expected   map[string]any `json:"expected"`
	}
	fixture(t, "patch.json", &f)
	out := runCandidate(t, candidateRequest{Operation: "map_patch", Request: requestValue(t, f)})
	if len(out.Cards) != 1 {
		t.Fatalf("patch produced %d cards, want exactly 1", len(out.Cards))
	}
	assertDiffCard(t, out.Cards[0], f.Expected)
}

func TestApprovalIsTwoChoicePendingApprovalDialog(t *testing.T) {
	var f map[string]any
	fixture(t, "interactions.json", &f)
	approval := f["approval"].(map[string]any)
	out := runCandidate(t, candidateRequest{Operation: "map_approval", Request: requestValue(t, approval)})
	if len(out.Cards) != 1 {
		t.Fatalf("approval produced %d cards, want exactly 1", len(out.Cards))
	}
	assertApprovalCard(t, out.Cards[0], approval)
}

func TestMultiQuestionInputIsQuestionnaireCardNotApproval(t *testing.T) {
	var f map[string]any
	fixture(t, "interactions.json", &f)
	questionnaire := f["questionnaire"].(map[string]any)
	out := runCandidate(t, candidateRequest{Operation: "map_questionnaire", Request: requestValue(t, questionnaire)})
	if len(out.Cards) != 1 {
		t.Fatalf("questionnaire produced %d cards, want exactly 1", len(out.Cards))
	}
	assertQuestionnaireCard(t, out.Cards[0], questionnaire)
	card := object(t, out.Cards[0], "QuestionnaireCard")
	if card["type"] == "ApprovalDialog" {
		t.Fatal("multi-question input was incorrectly collapsed into two-choice approval")
	}
}

func TestUnknownProviderFormatsAlwaysFallbackWithoutSilence(t *testing.T) {
	var f map[string]any
	fixture(t, "interactions.json", &f)
	for i, unknown := range f["unknown"].([]any) {
		t.Run(fmt.Sprintf("unknown_%d", i), func(t *testing.T) {
			out := runCandidate(t, candidateRequest{Operation: "map_unknown", Request: requestValue(t, unknown)})
			if len(out.Cards) != 1 {
				t.Fatalf("unknown input produced %d cards, want one FallbackRawCard", len(out.Cards))
			}
			assertFallbackCard(t, out.Cards[0], fmt.Sprintf("unknown_%d", i))
		})
	}
	// A non-object and an oversized provider object are distinct safety
	// boundaries and must not turn into an empty stream either.
	nonObject := runCandidate(t, candidateRequest{Operation: "map_unknown", Request: requestValue(t, "not a provider object")})
	if len(nonObject.Cards) != 1 {
		t.Fatalf("non-object unknown input produced %d cards, want one fallback", len(nonObject.Cards))
	}
	assertFallbackCard(t, nonObject.Cards[0], "non-object")

	oversized := map[string]any{"providerType": "cursor/oversized", "payload": strings.Repeat("z", 1<<20+1)}
	out := runCandidate(t, candidateRequest{Operation: "map_unknown", Request: requestValue(t, oversized)})
	if len(out.Cards) != 1 {
		t.Fatalf("oversized unknown input produced %d cards, want one fallback", len(out.Cards))
	}
	card := assertCardCommon(t, out.Cards[0], "FallbackRawCard")
	body := card["body"].(map[string]any)
	if stringField(t, body, "reason", "oversized fallback") != "oversized" {
		t.Fatalf("oversized input did not use reason=oversized")
	}
}

func TestFixturesCoverAllExpectedNativeTools(t *testing.T) {
	var cases []toolOutputFixture
	fixture(t, "tool_outputs.json", &cases)
	got := make([]string, 0, len(cases))
	for _, tc := range cases {
		got = append(got, tc.NativeTool)
	}
	sort.Strings(got)
	if len(got) != 34 {
		t.Fatalf("fixture count = %d, want 34", len(got))
	}
	for i := 1; i < len(got); i++ {
		if got[i] == got[i-1] {
			t.Fatalf("duplicate native tool %q", got[i])
		}
	}
}
