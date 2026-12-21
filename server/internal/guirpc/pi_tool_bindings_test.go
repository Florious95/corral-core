package guirpc

import (
	"context"
	"testing"
)

func toolRow(id, parent, call string) map[string]any {
	return historyRow(id, parent, "assistant", []map[string]any{{"type": "toolCall", "id": call, "name": "same-tool", "arguments": map[string]any{"same": "arguments"}}})
}
func toolResultRow(id, parent, call string) map[string]any {
	row := historyRow(id, parent, "toolResult", []map[string]any{{"type": "text", "text": "done"}})
	message := row["message"].(map[string]any)
	message["toolCallId"] = call
	return row
}
func toolActive(owner, call string, ended bool) piLiveCell {
	cell := piLiveCell{callID: call, assistantEnded: ended}
	cell.item.ID = owner
	return cell
}
func TestPiToolBindingsResolveUnfinishedNativeOccurrenceNotReusedCompletedID(t *testing.T) {
	rows := []map[string]any{toolRow("old-call", "", "same-id"), toolResultRow("old-result", "old-call", "same-id"), toolRow("unrelated", "old-result", "another-id"), toolRow("actual-call", "unrelated", "same-id")}
	h, budget := openHistory(t, rows)
	bindings, err := h.bindActiveTools(context.Background(), []piLiveCell{toolActive("stream-owner", "same-id", true)})
	if err != nil {
		t.Fatal(err)
	}
	binding := bindings.byOwner["stream-owner"]
	if binding.item.ID != nativeIdentity("actual-call\x000") || binding.item.ID == nativeIdentity("old-call\x000") || binding.item.BodyRef == "" || binding.location.Entry != nativeIdentity("actual-call") {
		t.Fatalf("wrong native owner: %+v", binding)
	}
	bindings.close()
	bindings.close()
	h.close()
	if budget.used != 0 {
		t.Fatal("binding/prefix cache leaked", budget.used)
	}
}
func TestPiToolBindingsRejectAmbiguousOrAlreadyPersistedOwner(t *testing.T) {
	for name, rows := range map[string][]map[string]any{
		"ambiguous":         {toolRow("old-unresolved", "", "same"), toolRow("new-unresolved", "old-unresolved", "same")},
		"already-persisted": {toolRow("call", "", "same"), toolResultRow("result", "call", "same")},
	} {
		t.Run(name, func(t *testing.T) {
			h, budget := openHistory(t, rows)
			before := budget.used
			if _, err := h.bindActiveTools(context.Background(), []piLiveCell{toolActive("owner", "same", true)}); err != HistoryError("source_unavailable") {
				t.Fatal("native lifecycle was guessed", err)
			}
			if budget.used != before {
				t.Fatal("failed binding leaked charge")
			}
		})
	}
}
func TestPiToolBindingsDoNotBindNotYetPersistedAssistantOrIdenticalToolText(t *testing.T) {
	h, _ := openHistory(t, []map[string]any{toolRow("first", "", "native-A"), toolRow("second", "first", "native-B")})
	bindings, err := h.bindActiveTools(context.Background(), []piLiveCell{toolActive("live-A", "native-A", true), toolActive("live-B", "native-B", true), toolActive("partial", "not-in-prefix", false)})
	if err != nil {
		t.Fatal(err)
	}
	defer bindings.close()
	if len(bindings.byOwner) != 2 || bindings.byOwner["live-A"].item.ID == bindings.byOwner["live-B"].item.ID {
		t.Fatal("text/arguments/tool name merged different real calls")
	}
	if _, exists := bindings.byOwner["partial"]; exists {
		t.Fatal("unpersisted assistant tool fabricated a prefix identity")
	}
}
