package guirpc

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func liveApply(t *testing.T, p *piLiveOwner, ordinal uint64, raw string) piLiveDelta {
	t.Helper()
	delta, err := p.apply(ordinal, []byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	// This helper simulates an immediate successful projection handoff. Tests of deferred
	// or orphan ownership call apply directly and must explicitly release only after adoption.
	ids := make([]string, 0, len(delta.upserts))
	for _, cell := range delta.upserts {
		ids = append(ids, cell.item.ID)
	}
	p.releaseCompleted(ids)
	return delta
}
func onlyLiveCell(t *testing.T, delta piLiveDelta) piLiveCell {
	t.Helper()
	if len(delta.upserts) != 1 {
		t.Fatalf("wanted 1 upsert, got %d", len(delta.upserts))
	}
	return delta.upserts[0]
}
func TestPiLiveOwnerPartialAcrossCutKeepsOneOwnerAndImmutableSnapshot(t *testing.T) {
	budget := &windowCacheBudget{}
	p := newPiLiveOwner("source", budget)
	defer p.close()
	liveApply(t, p, 1, `{"type":"message_start","message":{"role":"assistant","content":[]}}`)
	first := onlyLiveCell(t, liveApply(t, p, 2, `{"type":"message_update","assistantMessageEvent":{"type":"text_delta","contentIndex":0,"delta":"before"}}`))
	frozen := p.snapshot()
	if len(frozen) != 1 || frozen[0].body != "before" || !frozen[0].bodyKnown {
		t.Fatal(frozen)
	}
	after := onlyLiveCell(t, liveApply(t, p, 3, `{"type":"message_update","assistantMessageEvent":{"type":"text_delta","contentIndex":0,"delta":" after"}}`))
	final := onlyLiveCell(t, liveApply(t, p, 4, `{"type":"message_end","message":{"role":"assistant","content":[{"type":"text","text":"before after"}],"stopReason":"stop"}}`))
	if first.item.ID != after.item.ID || after.item.ID != final.item.ID || final.body != "before after" || final.item.Streaming || !final.bodyKnown {
		t.Fatalf("owner/full completion changed: %+v", final)
	}
	if frozen[0].body != "before" {
		t.Fatal("snapshot mutated by a suffix update")
	}
	if len(p.snapshot()) != 0 {
		t.Fatal("completed pre-cut message would duplicate persisted prefix")
	}
	liveApply(t, p, 5, `{"type":"agent_end"}`)
	if budget.used != 0 {
		t.Fatalf("completed active body retained: %d", budget.used)
	}
}
func TestPiLiveOwnerColdDeltaIsObservedSuffixUntilWholeMessageEnd(t *testing.T) {
	p := newPiLiveOwner("source", &windowCacheBudget{})
	defer p.close()
	partial := onlyLiveCell(t, liveApply(t, p, 1, `{"type":"message_update","assistantMessageEvent":{"type":"text_delta","contentIndex":0,"delta":"tail"}}`))
	if partial.item.ContentState != "observed_suffix" || partial.bodyKnown {
		t.Fatal("cold prefix was invented")
	}
	blockEnd := onlyLiveCell(t, liveApply(t, p, 2, `{"type":"message_update","assistantMessageEvent":{"type":"text_end","contentIndex":0,"content":"whole block"}}`))
	if blockEnd.item.ContentState != "observed_suffix" || blockEnd.bodyKnown {
		t.Fatal("block_end falsely completed the whole turn")
	}
	final := onlyLiveCell(t, liveApply(t, p, 3, `{"type":"message_end","message":{"role":"assistant","content":[{"type":"text","text":"authoritative full turn"}]}}`))
	if final.item.ID != partial.item.ID || !final.bodyKnown || final.item.ContentState != "" || final.body != "authoritative full turn" {
		t.Fatal("whole authoritative end did not converge the same owner")
	}
}
func TestPiLiveOwnerExecutionEndRetainedUntilActualToolResultPersistence(t *testing.T) {
	p := newPiLiveOwner("source", &windowCacheBudget{})
	defer p.close()
	liveApply(t, p, 1, `{"type":"message_start","message":{"role":"assistant","content":[]}}`)
	calls := liveApply(t, p, 2, `{"type":"message_end","message":{"role":"assistant","content":[{"type":"toolCall","id":"a","name":"bash","arguments":{"command":"a"}},{"type":"toolCall","id":"b","name":"bash","arguments":{"command":"b"}}]}}`)
	if len(calls.upserts) != 2 || len(p.snapshot()) != 2 {
		t.Fatal("native calls missing")
	}
	aID, bID := calls.upserts[0].item.ID, calls.upserts[1].item.ID
	liveApply(t, p, 3, `{"type":"tool_execution_start","toolCallId":"a","toolName":"bash"}`)
	aEnd := onlyLiveCell(t, liveApply(t, p, 4, `{"type":"tool_execution_end","toolCallId":"a","toolName":"bash","result":{"content":[{"type":"text","text":"A finished, not persisted"}]},"isError":false}`))
	if aEnd.item.ID != aID || aEnd.item.ToolPhase != "succeeded" || aEnd.output != "A finished, not persisted" || !aEnd.assistantEnded {
		t.Fatal("execution did not preserve its actual call")
	}
	for i := 0; i < 20; i++ {
		liveApply(t, p, uint64(5+i), `{"type":"agent_start"}`)
	}
	if len(p.snapshot()) != 2 {
		t.Fatal("parallel persistence gap discarded final result overlay")
	}
	aPersist := onlyLiveCell(t, liveApply(t, p, 25, `{"type":"message_end","message":{"role":"toolResult","toolCallId":"a","toolName":"bash","content":[{"type":"text","text":"A persisted"}]}}`))
	if aPersist.item.ID != aID || aPersist.output != "A persisted" {
		t.Fatal("persisted result created a second card")
	}
	remaining := p.snapshot()
	if len(remaining) != 1 || remaining[0].item.ID != bID {
		t.Fatal("persistence removed another call owner")
	}
	bEnd := onlyLiveCell(t, liveApply(t, p, 26, `{"type":"tool_execution_end","toolCallId":"b","result":{"content":[{"type":"text","text":"B done"}]},"isError":true}`))
	if bEnd.item.ID != bID || bEnd.item.ToolPhase != "failed" || len(p.snapshot()) != 1 {
		t.Fatal("B final overlay lost")
	}
}
func TestPiLiveOwnerReusedCallIDGetsNewOccurrenceAndAmbiguityFails(t *testing.T) {
	p := newPiLiveOwner("source", &windowCacheBudget{})
	defer p.close()
	var previous string
	for i := 0; i < 2; i++ {
		start := uint64(i*3 + 1)
		liveApply(t, p, start, `{"type":"message_start","message":{"role":"assistant","content":[]}}`)
		call := onlyLiveCell(t, liveApply(t, p, start+1, `{"type":"message_end","message":{"role":"assistant","content":[{"type":"toolCall","id":"reused","name":"bash","arguments":{}}]}}`))
		if call.item.ID == previous {
			t.Fatal("native call ID reuse globally merged occurrences")
		}
		previous = call.item.ID
		liveApply(t, p, start+2, `{"type":"message_end","message":{"role":"toolResult","toolCallId":"reused","content":[]}}`)
	}
	liveApply(t, p, 7, `{"type":"message_start","message":{"role":"assistant","content":[]}}`)
	_, err := p.apply(8, []byte(`{"type":"message_end","message":{"role":"assistant","content":[{"type":"toolCall","id":"ambiguous","name":"a"},{"type":"toolCall","id":"ambiguous","name":"b"}]}}`))
	if err == nil || len(p.cells) != 0 || !p.omitted {
		t.Fatal("ambiguous owners were guessed instead of local source failure")
	}
}
func TestPiLiveOwnerBudgetLossIsExplicitAndDoesNotLeak(t *testing.T) {
	budget := &windowCacheBudget{}
	held := int64((64 << 20) - 2048)
	if !budget.reserve(held) {
		t.Fatal("fixture reserve")
	}
	p := newPiLiveOwner("source", budget)
	liveApply(t, p, 1, `{"type":"message_start","message":{"role":"assistant","content":[]}}`)
	raw, _ := json.Marshal(map[string]any{"type": "message_update", "assistantMessageEvent": map[string]any{"type": "text_delta", "contentIndex": 0, "delta": strings.Repeat("x", 4096)}})
	if _, err := p.apply(2, raw); err != HistoryError("too_large") || !p.omitted {
		t.Fatal("capacity loss was hidden", err)
	}
	if budget.used != held {
		t.Fatalf("failed active adoption leaked %d", budget.used-held)
	}
	budget.release(held)
	p.close()
	if budget.used != 0 {
		t.Fatal(budget.used)
	}
}
func TestPiLiveOwnerSameMillisecondMessagesAndSanitizedImages(t *testing.T) {
	p := newPiLiveOwner("source", &windowCacheBudget{})
	defer p.close()
	var previous string
	for i := 0; i < 2; i++ {
		raw := `{"message":{"role":"user","timestamp":100,"content":[{"type":"text","text":"same"},{"type":"image","data":"BASE64_PRIVATE_BLOB","mimeType":"image/png"}],"apiKey":"OUTER_PRIVATE","baseUrl":"PRIVATE_ENDPOINT"}}`
		var event map[string]any
		_ = json.Unmarshal([]byte(raw), &event)
		event["type"] = "message_start"
		encoded, _ := json.Marshal(event)
		first, err := p.apply(uint64(i*2+1), encoded)
		if err != nil {
			t.Fatal(err)
		}
		cell := onlyLiveCell(t, first)
		event["type"] = "message_end"
		encoded, _ = json.Marshal(event)
		final, err := p.apply(uint64(i*2+2), encoded)
		if err != nil {
			t.Fatal(err)
		}
		end := onlyLiveCell(t, final)
		if cell.item.ID == previous || cell.item.ID != end.item.ID || cell.item.ImageCount != 1 || cell.body != "same" {
			t.Fatal("timestamp dedup/image normalization failed")
		}
		previous = cell.item.ID
		for _, forbidden := range []string{"BASE64_PRIVATE_BLOB", "OUTER_PRIVATE", "PRIVATE_ENDPOINT"} {
			if strings.Contains(fmt.Sprint(cell.item)+cell.body, forbidden) {
				t.Fatal("opaque metadata retained")
			}
		}
	}
}
