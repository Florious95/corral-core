package guirpc

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"
)

// Pi 1.10 emits nested tool events but persists only the codemode parent.
func TestPiWindowSourceNestedTools(t *testing.T) {
	for _, opening := range []bool{true, false} {
		phase := "live"
		if opening {
			phase = "seal"
		}
		t.Run(phase, func(t *testing.T) {
			call := map[string]any{"type": "message", "id": "parent", "parentId": "", "message": map[string]any{
				"role": "assistant", "content": []any{map[string]any{"type": "toolCall", "id": "p", "name": "codemode", "arguments": map[string]any{}}},
			}}
			s, v, h, writes := sourceViewFixture(t, []map[string]any{call})
			sourceCut(t, s, v, writes)
			s.ingest([]byte(`{"type":"tool_execution_start","toolCallId":"p","toolName":"codemode"}`))
			if !opening {
				sourceSeal(t, v, h)
			}
			s.ingest([]byte(`{"type":"tool_execution_start","toolCallId":"p/1","parentToolCallId":"p","toolName":"bash"}`))
			if opening {
				if err := v.seal(context.Background(), h); err != nil {
					t.Fatalf("phase=seal: %v", err)
				}
			}
			s.ingest([]byte(`{"type":"tool_execution_update","toolCallId":"p/1","parentToolCallId":"p","toolName":"bash","partialResult":{"content":[{"type":"text","text":"child"}]}}`))
			s.ingest([]byte(`{"type":"tool_execution_end","toolCallId":"p/1","parentToolCallId":"p","toolName":"bash","result":{"content":[]}}`))
			if len(v.desired) != 1 {
				t.Fatalf("phase=live: child demanded a separate owner, got %d cells", len(v.desired))
			}
			s.ingest([]byte(`{"type":"tool_execution_end","toolCallId":"p","toolName":"codemode","result":{"content":[{"type":"text","text":"parent result"}]}}`))
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			change, err := v.Next(ctx)
			if err != nil || change.ResyncReason != "" || change.Update == nil || len(change.Update.Upserts) != 1 {
				t.Fatalf("phase=live: expected only the parent, got %+v, %v", change, err)
			}
			item := change.Update.Upserts[0]
			if item.ID != nativeIdentity("parent\x000") || item.ToolPhase != "succeeded" || !strings.Contains(item.Summary, "parent result") {
				t.Fatalf("parent result lost: %+v", item)
			}
		})
	}
}

func TestPiWindowTopLevelUnknownToolStillRequiresProof(t *testing.T) {
	s, v, h, writes := sourceViewFixture(t, nil)
	sourceCut(t, s, v, writes)
	s.ingest([]byte(`{"type":"tool_execution_start","toolCallId":"p/1","toolName":"bash"}`))
	if err := v.seal(context.Background(), h); err != HistoryError("source_unavailable") {
		t.Fatalf("slash alone must not bypass ownership proof: %v", err)
	}
}

func secondSourceView(t *testing.T, first *piSourceWindow) *piSourceWindow {
	t.Helper()
	v, err := first.source.newView("second-ref", "second-view", first.stream, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := v.source.freeze(v, 99); err != nil {
		t.Fatal(err)
	}
	h, err := makePiWindowHistory(nil, 0, "", nil, v.view, "epoch", 0, v.source.budget, false)
	if err != nil {
		t.Fatal(err)
	}
	sourceSeal(t, v, h)
	t.Cleanup(v.Close)
	return v
}
func takeSourceControl(t *testing.T, v *piSourceWindow, id, kind string) string {
	t.Helper()
	change, err := v.Next(context.Background())
	if err != nil || len(change.Control) == 0 {
		t.Fatal(change, err)
	}
	var response struct {
		ID      string `json:"id"`
		Command string `json:"command"`
	}
	if json.Unmarshal(change.Control, &response) != nil || response.ID != id || response.Command != kind {
		t.Fatal(string(change.Control))
	}
	return string(change.Control)
}
func TestPiWindowSourceWireIDsSeparateSameClientIDAndSameCommandAcrossViews(t *testing.T) {
	s, a, h, writes := sourceViewFixture(t, nil)
	sourceCut(t, s, a, writes)
	sourceSeal(t, a, h)
	b := secondSourceView(t, a)
	for _, kind := range []string{"get_state", "get_commands"} {
		if err := a.Command(context.Background(), json.RawMessage(`{"id":"client-1","type":"`+kind+`"}`)); err != nil {
			t.Fatal(err)
		}
		aw := takeCutWrite(t, writes, kind)
		if err := b.Command(context.Background(), json.RawMessage(`{"id":"client-1","type":"`+kind+`"}`)); err != nil {
			t.Fatal(err)
		}
		bw := takeCutWrite(t, writes, kind)
		if aw["id"] == bw["id"] || aw["id"] == "client-1" || bw["id"] == "client-1" {
			t.Fatal("external client IDs reached shared native boundary", aw, bw)
		}
		s.w.respond(aw["id"].(string), kind, nil, nil)
		a.source.mu.Lock()
		ac, bc, bPending := len(a.controls), len(b.controls), b.commands["client-1"]
		a.source.mu.Unlock()
		if ac != 1 || bc != 0 || !bPending {
			t.Fatal("reply crossed owner", ac, bc, bPending)
		}
		takeSourceControl(t, a, "client-1", kind)
		s.w.respond(bw["id"].(string), kind, nil, nil)
		takeSourceControl(t, b, "client-1", kind)
	}
	if len(a.source.commands) != 0 {
		t.Fatal("settled wire mapping leaked")
	}
}
func TestPiWindowSourceLateReplyAfterCloseCannotSettleReusedClientID(t *testing.T) {
	s, a, h, writes := sourceViewFixture(t, nil)
	sourceCut(t, s, a, writes)
	sourceSeal(t, a, h)
	b := secondSourceView(t, a)
	if err := a.Command(context.Background(), json.RawMessage(`{"id":"same","type":"get_state"}`)); err != nil {
		t.Fatal(err)
	}
	old := takeCutWrite(t, writes, "get_state")
	a.Close()
	if err := b.Command(context.Background(), json.RawMessage(`{"id":"same","type":"get_state"}`)); err != nil {
		t.Fatal(err)
	}
	fresh := takeCutWrite(t, writes, "get_state")
	s.w.respond(old["id"].(string), "get_state", nil, nil)
	if len(b.controls) != 0 || !b.commands["same"] || old["id"] == fresh["id"] {
		t.Fatal("late old reply settled current command")
	}
	s.w.respond(fresh["id"].(string), "get_state", nil, nil)
	takeSourceControl(t, b, "same", "get_state")
	b.Close()
	if a.source.budget.used != 0 {
		t.Fatal("close leaked wire/cache charge", a.source.budget.used)
	}
}
func TestPiWindowSourceImmediateNativeFailureUsesOriginalOwnerIDExactlyOnce(t *testing.T) {
	s, v, h, writes := sourceViewFixture(t, nil)
	sourceCut(t, s, v, writes)
	sourceSeal(t, v, h)
	s.w.inputMu.Lock()
	s.w.stdin = contextInputFunc(func(context.Context, []byte) error { return errNoAgent })
	s.w.inputMu.Unlock()
	before := v.source.budget.used
	if err := v.Command(context.Background(), json.RawMessage(`{"id":"failed","type":"get_state"}`)); err != nil {
		t.Fatal(err)
	}
	body := takeSourceControl(t, v, "failed", "get_state")
	if !strings.Contains(body, `"success":false`) || len(v.controls) != 0 || len(v.source.commands) != 0 || v.source.budget.used != before {
		t.Fatal("failure lost/double-settled owner or leaked", body)
	}
}
func TestPiWindowSourceControlArrivingDuringAliasReadDoesNotWaitForIt(t *testing.T) {
	call := map[string]any{"type": "message", "id": "native-call-entry", "parentId": "", "message": map[string]any{"role": "assistant", "content": []any{map[string]any{"type": "toolCall", "id": "call", "name": "bash", "arguments": map[string]string{"command": "real"}}}}}
	s, v, h, writes := sourceViewFixture(t, []map[string]any{call})
	sourceCut(t, s, v, writes)
	sourceSeal(t, v, h)
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	h.beforeNext = func(ctx context.Context) error {
		once.Do(func() { close(entered) })
		select {
		case <-release:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	s.ingest([]byte(`{"type":"tool_execution_start","toolCallId":"call","toolName":"bash","args":{"command":"real"}}`))
	if err := v.Command(context.Background(), json.RawMessage(`{"id":"control","type":"get_commands"}`)); err != nil {
		t.Fatal(err)
	}
	wire := takeCutWrite(t, writes, "get_commands")
	done := make(chan WindowChange, 1)
	go func() { change, _ := v.Next(context.Background()); done <- change }()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("resolver did not enter controlled native read")
	}
	s.w.respond(wire["id"].(string), "get_commands", nil, nil)
	select {
	case change := <-done:
		if !strings.Contains(string(change.Control), `"id":"control"`) {
			t.Fatal("control lost", change)
		}
	case <-time.After(time.Second):
		t.Fatal("control waited for blocked history read")
	}
	if v.sent != v.meta.SnapshotSeq {
		t.Fatal("unresolved alias advanced live watermark")
	}
	close(release)
	change, err := v.Next(context.Background())
	if err != nil || change.Update == nil || len(change.Update.Upserts) != 1 || change.Update.Upserts[0].ID != nativeIdentity("native-call-entry\x000") {
		t.Fatal("resolved data not canonically adopted", change, err)
	}
	v.resolverWorkers.Wait()
	v.Close()
	if v.source.budget.used != 0 {
		t.Fatal("resolver/cache leaked", v.source.budget.used)
	}
}
func TestPiWindowSourceCloseCancelsOneAliasJobAndKeepsInflightCacheCharged(t *testing.T) {
	call := map[string]any{"type": "message", "id": "entry", "parentId": "", "message": map[string]any{"role": "assistant", "content": []any{map[string]any{"type": "toolCall", "id": "call", "name": "bash", "arguments": map[string]string{"command": "real"}}}}}
	s, v, h, writes := sourceViewFixture(t, []map[string]any{call})
	sourceCut(t, s, v, writes)
	sourceSeal(t, v, h)
	entered := make(chan struct{})
	var once sync.Once
	h.beforeNext = func(ctx context.Context) error { once.Do(func() { close(entered) }); <-ctx.Done(); return ctx.Err() }
	s.ingest([]byte(`{"type":"tool_execution_start","toolCallId":"call","toolName":"bash"}`))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	go func() { _, _ = v.Next(ctx); close(done) }()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("resolver did not begin")
	}
	v.Close()
	v.resolverWorkers.Wait()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Next did not wake on Close")
	}
	if v.Valid() || v.source.budget.used != 0 || len(v.source.budget.resolverSlots) != 0 || s.ctx.Err() != nil {
		t.Fatal("resolver lifetime/cache escaped view")
	}
}
