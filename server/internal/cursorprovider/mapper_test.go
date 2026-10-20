package cursorprovider

import (
	"bytes"
	"encoding/json"
	"errors"
	"testing"
)

func testMapper(t *testing.T) *Mapper {
	t.Helper()
	m, err := NewMapper(testStore(t), uuid(), uuid(), "fixture-native-session", func(string, json.RawMessage) bool { return true })
	if err != nil {
		t.Fatal(err)
	}
	return m
}
func toolCard(t *testing.T, m *Mapper, raw string) Card {
	t.Helper()
	cards, err := m.MapTool(json.RawMessage(raw))
	if err != nil {
		t.Fatal(err)
	}
	if len(cards) == 0 || cards[0].Type != "ToolExecutionCard" {
		t.Fatal("tool projection missing")
	}
	return cards[0]
}

func TestToolPatchIdentityAndRealFailure(t *testing.T) {
	m := testMapper(t)
	first := toolCard(t, m, `{"sessionUpdate":"tool_call","toolCallId":"native-1","title":"shell","status":"pending","rawInput":17}`)
	second := toolCard(t, m, `{"sessionUpdate":"tool_call_update","toolCallId":"native-1","status":"in_progress","title":null,"rawInput":null}`)
	body := second.Body.(ToolBody)
	if second.CardID != first.CardID || second.Locator != first.Locator || second.Revision <= first.Revision || body.ToolName != "shell" || body.InputPreview != "17" || body.ExitCode != nil {
		t.Fatal("patch identity/omission violated")
	}
	failed := toolCard(t, m, `{"sessionUpdate":"tool_call_update","toolCallId":"native-1","status":"completed","rawOutput":{"exitCode":7}}`)
	if b := failed.Body.(ToolBody); b.Status != "failed" || b.ExitCode == nil || *b.ExitCode != 7 {
		t.Fatal("completed hid failed result")
	}
	late := toolCard(t, m, `{"sessionUpdate":"tool_call_update","toolCallId":"native-1","status":"in_progress"}`)
	if late.Body.(ToolBody).Status != "failed" {
		t.Fatal("late update resurrected execution")
	}
	restarted, err := NewMapper(m.store, m.session, m.instance, m.nativeSession, m.disclose)
	if err != nil {
		t.Fatal(err)
	}
	same := toolCard(t, restarted, `{"sessionUpdate":"tool_call_update","toolCallId":"native-1","rawInput":null}`)
	if same.CardID != first.CardID {
		t.Fatal("identity lost across mapper restart")
	}
}
func TestToolUnknownAndNestedErrorEvidence(t *testing.T) {
	m := testMapper(t)
	for _, tc := range []struct{ out, want string }{{`{"data":"the word error is harmless"}`, "unknown"}, {`{"result":{"case":"error","value":{"error":"failure"}}}`, "failed"}, {`{"result":{"case":"success","value":{}}}`, "succeeded"}, {`{"permissionDenied":true}`, "failed"}, {`false`, "unknown"}} {
		c := toolCard(t, m, `{"sessionUpdate":"tool_call","toolCallId":"`+uuid()+`","title":"fixture","status":"completed","rawOutput":`+tc.out+`}`)
		if c.Body.(ToolBody).Status != tc.want {
			t.Fatalf("expected %s", tc.want)
		}
	}
}
func TestFallbackIsLosslessAndDisclosureIsNotBypassed(t *testing.T) {
	m := testMapper(t)
	raw := bytes.Repeat([]byte("x"), (1<<20)+1)
	c, err := m.Fallback("future", raw, "oversized")
	if err != nil {
		t.Fatal(err)
	}
	stored, err := m.store.ReadBlob(c.RawResource.SHA256)
	if err != nil || !bytes.Equal(stored, raw) {
		t.Fatal("fallback source not preserved")
	}
	if c.Body.(FallbackBody).TextPreview == "" {
		t.Fatal("empty fallback")
	}
	m.disclose = func(string, json.RawMessage) bool { return false }
	if _, err := m.Fallback("secret", []byte("secret"), "unsupported"); !errors.Is(err, ErrDisclosureDenied) {
		t.Fatal("security failure downgraded into readable fallback")
	}
}
func TestGenericDiffCannotForgeStructuredPatch(t *testing.T) {
	m := testMapper(t)
	cards, err := m.MapTool(json.RawMessage(`{"sessionUpdate":"tool_call","toolCallId":"diff","title":"edit","status":"completed","content":[{"type":"diff","path":"a.go","oldText":"fragment","newText":"fragment changed"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(cards) != 2 || cards[1].Type != "FallbackRawCard" {
		t.Fatal("unproven diff became an applicable patch")
	}
}
