package guirpc

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/agentmirror/agentmirror/internal/protocol"
)

func renderFixture(t *testing.T, message string) []nativeRenderBlock {
	t.Helper()
	var blocks []nativeRenderBlock
	if err := renderPiEntry(piSessionEntry{Type: "message", ID: "native-entry", Message: json.RawMessage(message)}, func(b nativeRenderBlock) error { blocks = append(blocks, b); return nil }); err != nil {
		t.Fatal(err)
	}
	return blocks
}
func TestNativeHistorySplitsAssistantBlocksNotWholeTurns(t *testing.T) {
	var content []map[string]any
	for i := 0; i < 900; i++ {
		content = append(content, map[string]any{"type": "text", "text": "same text"})
	}
	raw, _ := json.Marshal(map[string]any{"role": "assistant", "content": content, "timestamp": 1})
	var tail []nativeRenderBlock
	count := 0
	if err := renderPiEntry(piSessionEntry{Type: "message", ID: "entry", Message: raw}, func(b nativeRenderBlock) error {
		count++
		tail = append(tail, b)
		if len(tail) > protocol.ConversationInitialItems {
			copy(tail, tail[1:])
			tail = tail[:protocol.ConversationInitialItems]
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if count != 900 || len(tail) != 40 || tail[0].index != 860 || tail[39].index != 899 {
		t.Fatalf("rendered=%d tail=%d indexes=%d..%d", count, len(tail), tail[0].index, tail[len(tail)-1].index)
	}
}
func TestNativeHistorySummariesRespectUtf8BytesAndDiscloseDeferredBody(t *testing.T) {
	text := strings.Repeat("汉😀", 1000)
	raw, _ := json.Marshal(map[string]any{"role": "assistant", "content": []map[string]any{{"type": "text", "text": text}, {"type": "thinking", "thinking": text, "redacted": true}}})
	blocks := renderFixture(t, string(raw))
	if len(blocks) != 2 {
		t.Fatal(len(blocks))
	}
	for _, b := range blocks {
		if len(b.item.Summary) > 1024 || !utf8.ValidString(b.item.Summary) || b.item.BodyState != "deferred" || !strings.HasPrefix(text, b.item.Summary) {
			t.Fatalf("bad summary bytes=%d state=%s", len(b.item.Summary), b.item.BodyState)
		}
	}
	if !blocks[1].item.Redacted {
		t.Fatal("redaction metadata lost")
	}
}
func TestNativeHistoryOmitsSignaturesEndpointsImageDataAndRawArguments(t *testing.T) {
	blocks := renderFixture(t, `{"role":"assistant","apiKey":"PRIVATE_KEY_SENTINEL","baseUrl":"PRIVATE_ENDPOINT_SENTINEL","content":[{"type":"text","text":"visible","textSignature":"PRIVATE_SIGNATURE_SENTINEL"},{"type":"toolCall","id":"native-call","name":"read","arguments":{"private":"PRIVATE_ARGUMENT_SENTINEL"}},{"type":"image","data":"PRIVATE_IMAGE_SENTINEL"}]}`)
	if len(blocks) != 2 || blocks[1].callID != "native-call" || blocks[1].item.BodyState != "deferred" {
		t.Fatalf("blocks=%+v", blocks)
	}
	items := []protocol.ConversationHistoryItem{blocks[0].item, blocks[1].item}
	raw, _ := json.Marshal(items)
	if strings.Contains(string(raw), "PRIVATE_") {
		t.Fatalf("opaque metadata leaked: %s", raw)
	}
}
func TestNativeHistoryCountsImagesButDoesNotTransmitBase64(t *testing.T) {
	blocks := renderFixture(t, `{"role":"user","content":[{"type":"text","text":"one"},{"type":"image","data":"private"},{"type":"text","text":"two"}]}`)
	if len(blocks) != 1 || blocks[0].item.Summary != "one\ntwo" || blocks[0].item.ImageCount != 1 || blocks[0].item.BodyState != "complete" {
		t.Fatalf("%+v", blocks)
	}
}
func TestNativeHistoryDoesNotEmitDuplicateToolResultCard(t *testing.T) {
	if blocks := renderFixture(t, `{"role":"toolResult","toolCallId":"native-call","content":[{"type":"text","text":"result"}]}`); len(blocks) != 0 {
		t.Fatal("tool result must be paired with its real assistant occurrence")
	}
}
func TestNativeHistoryNormalizesDisplayedCustomMessageEntry(t *testing.T) {
	entry := piSessionEntry{Type: "custom_message", ID: "custom", Content: json.RawMessage(`"visible custom"`), Display: true, Timestamp: "2026-10-13T00:00:00Z"}
	var items []nativeRenderBlock
	if err := renderPiEntry(entry, func(b nativeRenderBlock) error { items = append(items, b); return nil }); err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].item.Kind != "notice" || items[0].item.Summary != "visible custom" || items[0].item.TimestampMS == 0 {
		t.Fatalf("%+v", items)
	}
	entry.Display = false
	if err := renderPiEntry(entry, func(nativeRenderBlock) error { t.Fatal("hidden custom entry rendered"); return nil }); err != nil {
		t.Fatal(err)
	}
}

func TestNativeHistoryMalformedContentFailsInsteadOfPretendingCompleteEmpty(t *testing.T) {
	for _, raw := range []string{`{"role":"assistant","content":{}}`, `{"role":"user","content":[1]}`} {
		err := renderPiEntry(piSessionEntry{Type: "message", Message: json.RawMessage(raw)}, func(nativeRenderBlock) error { return nil })
		if err == nil {
			t.Fatal("malformed native content was hidden")
		}
	}
}
