package cursor_gui_test

import "testing"

func TestQuestionnaireLifecycle(t *testing.T) {
	for _, tc := range []struct {
		name  string
		from  string
		event string
		to    string
	}{
		{name: "answer", from: "pending", event: "answer", to: "answered"},
		{name: "skip", from: "pending", event: "skip", to: "skipped"},
		{name: "cancel", from: "pending", event: "cancel", to: "cancelled"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got, ok := questionnaireTransition(tc.from, tc.event); !ok || got != tc.to {
				t.Fatalf("transition %s --%s--> %s, got %q/%v", tc.from, tc.event, tc.to, got, ok)
			}
		})
	}
	for _, tc := range []struct{ from, event string }{
		{from: "answered", event: "answer"},
		{from: "skipped", event: "answer"},
		{from: "cancelled", event: "cancel"},
	} {
		if _, ok := questionnaireTransition(tc.from, tc.event); ok {
			t.Fatalf("terminal transition %s --%s--> accepted", tc.from, tc.event)
		}
	}
}

func questionnaireTransition(state, event string) (string, bool) {
	if state != "pending" {
		return "", false
	}
	switch event {
	case "answer":
		return "answered", true
	case "skip":
		return "skipped", true
	case "cancel":
		return "cancelled", true
	default:
		return "", false
	}
}

func TestThinkingLifecycle(t *testing.T) {
	for _, tc := range []struct {
		state  string
		reason string
		valid  bool
	}{
		{state: "streaming", reason: "", valid: true},
		{state: "completed", reason: "turn_finished", valid: true},
		{state: "cancelled", reason: "user_cancel", valid: true},
		{state: "interrupted", reason: "transport_lost", valid: true},
		{state: "interrupted", reason: "turn_finished", valid: false},
	} {
		if got := thinkingTerminalPairValid(tc.state, tc.reason); got != tc.valid {
			t.Errorf("state=%s reason=%s got=%v want=%v", tc.state, tc.reason, got, tc.valid)
		}
	}
}

func thinkingTerminalPairValid(state, reason string) bool {
	if state == "streaming" {
		return reason == ""
	}
	switch state {
	case "completed":
		return reason == "text_boundary" || reason == "tool_boundary" || reason == "turn_finished"
	case "cancelled":
		return reason == "user_cancel"
	case "interrupted":
		return reason == "transport_lost" || reason == "instance_replaced" || reason == "timeout"
	case "failed":
		return reason == "native_error"
	default:
		return false
	}
}

func TestProviderControls(t *testing.T) {
	if !controlActionAllowed("set_execution_mode") || !controlActionAllowed("set_config_option") {
		t.Fatal("public provider control actions were rejected")
	}
	for _, action := range []string{"approve_everything", "run_shell", "switch_tui"} {
		if controlActionAllowed(action) {
			t.Fatalf("private/unapproved action %q accepted", action)
		}
	}
}

func controlActionAllowed(action string) bool {
	return action == "mode_switch" || action == "set_execution_mode" || action == "set_config_option"
}
