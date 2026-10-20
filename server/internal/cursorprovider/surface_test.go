package cursorprovider

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestVerifiedPatchCoordinatesAndUnsafeFallback(t *testing.T) {
	m := testMapper(t)
	patch := []byte("--- a/src/a.go\n+++ b/src/a.go\n@@ -10,2 +10,2 @@\n unchanged\n-before\n+after\n")
	card, err := m.MapTrustedPatch(patch)
	if err != nil {
		t.Fatal(err)
	}
	if card.Type != "FileDiffCard" {
		t.Fatal("verified patch did not map")
	}
	body := card.Body.(DiffBody)
	h := body.Files[0].Hunks[0]
	if h.OldStart != 10 || h.NewStart != 10 || h.OldLines != 2 || h.NewLines != 2 || len(h.Lines) != 3 {
		t.Fatal("fabricated hunk coordinates/counts")
	}
	for _, invalid := range []string{strings.ReplaceAll(string(patch), "src/a.go", "../outside"), strings.ReplaceAll(string(patch), "-10,2", "-10,3")} {
		c, err := m.MapTrustedPatch([]byte(invalid))
		if err != nil {
			t.Fatal(err)
		}
		if c.Type != "FallbackRawCard" {
			t.Fatal("invalid patch promoted")
		}
	}
	large := "--- a/a.go\n+++ b/a.go\n@@ -1,201 +1,201 @@\n" + strings.Repeat(" x\n", 201)
	c, err := m.MapTrustedPatch([]byte(large))
	if err != nil {
		t.Fatal(err)
	}
	b := c.Body.(DiffBody)
	if !b.Truncated || b.DiffResource == nil || len(b.Files[0].Hunks) != 0 {
		t.Fatal("partial hunk pretended complete")
	}
}
func TestThinkingTruthfulBoundariesAndDowngrade(t *testing.T) {
	m := testMapper(t)
	turn := uuid()
	if c, err := m.AppendThought(turn, ""); err != nil || c != nil {
		t.Fatal("empty event created thinking")
	}
	first, err := m.AppendThought(turn, "public ")
	if err != nil {
		t.Fatal(err)
	}
	second, err := m.AppendThought(turn, "thought")
	if err != nil {
		t.Fatal(err)
	}
	if second.CardID != first.CardID || second.Body.(ThinkingBody).TextPreview != "public thought" {
		t.Fatal("segment did not append")
	}
	lost, err := m.FinishThought(turn, "interrupted", "transport_lost")
	if err != nil {
		t.Fatal(err)
	}
	if lost.Body.(ThinkingBody).State != "interrupted" {
		t.Fatal("EOF manufactured completion")
	}
	sealed, err := m.FinishThought(turn, "completed", "turn_finished")
	if err != nil {
		t.Fatal(err)
	}
	if sealed.Revision != lost.Revision || sealed.Body.(ThinkingBody).State != "interrupted" {
		t.Fatal("sealed segment changed")
	}
	fresh, err := m.AppendThought(turn, "new public phase")
	if err != nil {
		t.Fatal(err)
	}
	if fresh.CardID == first.CardID {
		t.Fatal("sealed segment revived")
	}
	fallback, err := m.ProjectForCapabilities(*fresh, false, false)
	if err != nil {
		t.Fatal(err)
	}
	if fallback.Type != "FallbackRawCard" || fallback.CardID != fresh.CardID || fallback.Revision != fresh.Revision {
		t.Fatal("v1 downgrade changed identity")
	}
	raw, err := json.Marshal(fallback)
	if err != nil || strings.Contains(string(raw), "segment_id") {
		t.Fatal("new body leaked into v1 card")
	}
	big, err := m.AppendThought(uuid(), strings.Repeat("x", 4097))
	if err != nil {
		t.Fatal(err)
	}
	b := big.Body.(ThinkingBody)
	if b.PreviewComplete || b.ContentResource == nil {
		t.Fatal("incomplete thinking has no complete source")
	}
}
func TestToolContentReplacesAndOmittedOutputPreservesEvidence(t *testing.T) {
	m := testMapper(t)
	first := toolCard(t, m, `{"sessionUpdate":"tool_call","toolCallId":"content","status":"completed","rawOutput":{"exitCode":0},"content":[{"type":"content","content":{"type":"text","text":"first"}}]}`)
	second := toolCard(t, m, `{"sessionUpdate":"tool_call_update","toolCallId":"content","status":"completed","rawOutput":null,"content":[]}`)
	if second.CardID != first.CardID || second.Body.(ToolBody).Status != "succeeded" {
		t.Fatal("null/omission lost success evidence")
	}
	cards, err := m.MapTool(json.RawMessage(`{"sessionUpdate":"tool_call","toolCallId":"content-only","content":[{"type":"content","content":{"type":"text","text":"old"}}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if cards[0].Body.(ToolBody).OutputPreview != "old" {
		t.Fatal("content output missing")
	}
	cards, err = m.MapTool(json.RawMessage(`{"sessionUpdate":"tool_call_update","toolCallId":"content-only","content":[]}`))
	if err != nil {
		t.Fatal(err)
	}
	if cards[0].Body.(ToolBody).OutputPreview != "" {
		t.Fatal("content appended instead of replaced")
	}
}
