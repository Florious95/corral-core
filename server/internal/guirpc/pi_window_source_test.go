package guirpc

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/agentmirror/agentmirror/internal/bridge"
	"github.com/agentmirror/agentmirror/internal/protocol"
)

func sourceViewFixture(t *testing.T, rows []map[string]any) (*session, *piSourceWindow, *piWindowHistory, chan map[string]any) {
	t.Helper()
	s, writes := cutSession(t)
	budget := &windowCacheBudget{}
	source := s.w.piSource(budget)
	v, err := source.newView("fixture-ref", "view", s.w.stream, nil)
	if err != nil {
		t.Fatal(err)
	}
	file, size, leaf := newWindowFile(t, rows)
	h, err := makePiWindowHistory(file, size, leaf, nil, "view", "epoch", 0, budget, false)
	if err != nil {
		t.Fatal(err)
	}
	v.history = h
	t.Cleanup(v.Close)
	return s, v, h, writes
}
func sourceCut(t *testing.T, s *session, v *piSourceWindow, writes chan map[string]any) {
	t.Helper()
	done := make(chan cutResult, 1)
	go func() {
		cut, err := s.w.capturePiCut(s.ctx, "actual-owner", "", func(F uint64) (any, error) { return v.source.freeze(v, F) })
		done <- cutResult{cut, err}
	}()
	marker := takeCutWrite(t, writes, "get_state")
	cutReply(s, marker, `{"sessionId":"actual-session","isStreaming":true,"isCompacting":false,"pendingMessageCount":0}`)
	query := takeCutWrite(t, writes, "get_entries")
	cutReply(s, query, `{"entries":[],"leafId":null}`)
	if result := <-done; result.err != nil || result.cut.ordinal != v.cut.ordinal {
		t.Fatalf("cut=%+v err=%v", result.cut, result.err)
	}
}
func sourceSeal(t *testing.T, v *piSourceWindow, h *piWindowHistory) {
	t.Helper()
	if err := v.seal(context.Background(), h); err != nil {
		t.Fatal(err)
	}
	v.meta.SessionID = "actual-session"
}
func sourceBody(t *testing.T, v *piSourceWindow, item protocol.ConversationHistoryItem) string {
	t.Helper()
	cursor, full := v.meta.WindowToken, ""
	for i := 0; i < 100; i++ {
		page, err := v.History(context.Background(), protocol.ConversationHistoryRequest{ViewID: v.view, RequestID: "body", Op: "body", Cursor: cursor, BodyRef: item.BodyRef})
		if err != nil {
			t.Fatal(err)
		}
		encoded, _ := json.Marshal(page)
		if len(encoded) > protocol.ConversationBodyBytes {
			t.Fatalf("body envelope bytes=%d > limit=%d history_support=%s source_omitted=%t", len(encoded), protocol.ConversationBodyBytes, page.HistorySupport, page.SourceOmitted)
		}
		full += page.Body
		if page.BodyComplete {
			return full
		}
		cursor = page.BodyCursor
	}
	t.Fatal("body did not converge")
	return ""
}
func TestPiWindowSourceActualIngressSeamAndHistoryNeverAdvanceLive(t *testing.T) {
	rows := []map[string]any{}
	parent := ""
	for i := 0; i < 120; i++ {
		id := fmt.Sprintf("n-%03d", i)
		rows = append(rows, historyRow(id, parent, "user", id))
		parent = id
	}
	s, v, h, writes := sourceViewFixture(t, rows)
	s.ingest([]byte(`{"type":"message_start","message":{"role":"assistant","content":[{"type":"text","text":"part"}]}}`))
	sourceCut(t, s, v, writes)
	s.ingest([]byte(`{"type":"message_update","assistantMessageEvent":{"type":"text_delta","contentIndex":0,"delta":"-after-F"}}`))
	sourceSeal(t, v, h)
	H := v.meta.SnapshotSeq
	page, err := v.History(context.Background(), protocol.ConversationHistoryRequest{ViewID: v.view, RequestID: "p", Op: "initial", Cursor: h.initial})
	if err != nil || len(page.Items) != 40 || page.Items[39].Summary != "part-after-F" {
		t.Fatalf("bad seam: %+v %v", page, err)
	}
	id := page.Items[39].ID
	s.ingest([]byte(`{"type":"message_end","message":{"role":"assistant","content":[{"type":"text","text":"final"}]}}`))
	change, err := v.Next(context.Background())
	if err != nil || change.Update == nil || len(change.Update.Upserts) != 1 || change.Update.Upserts[0].ID != id || change.Update.Upserts[0].Summary != "final" || change.Update.BaseSeq != H {
		t.Fatalf("bad stable live handoff %+v %v", change, err)
	}
	if v.Applied("wrong-epoch", change.Update.CommitSeq) == nil || v.Applied("epoch", change.Update.CommitSeq+1) == nil {
		t.Fatal("invalid acknowledgement accepted")
	}
	before := v.applied
	older, err := v.History(context.Background(), protocol.ConversationHistoryRequest{ViewID: v.view, RequestID: "old", Op: "before", Cursor: page.BeforeCursor})
	if err != nil || older.SnapshotSeq != H || v.applied != before {
		t.Fatal("history advanced live", older, err)
	}
	again, err := v.History(context.Background(), protocol.ConversationHistoryRequest{ViewID: v.view, RequestID: "again", Op: "initial", Cursor: h.initial})
	if err != nil || again.Items[39].Summary != "part-after-F" {
		t.Fatal("live mutated immutable H", again, err)
	}
	if err := v.Applied("epoch", change.Update.CommitSeq); err != nil {
		t.Fatal(err)
	}
	v.Close()
	if v.source.budget.used != 0 || s.ctx.Err() != nil {
		t.Fatalf("close leaked/owns native: cache=%d native=%v", v.source.budget.used, s.ctx.Err())
	}
}
func TestPiWindowSourceImmutableHBodyAndCommittedBodyAreNotUncommittedDesired(t *testing.T) {
	s, v, h, writes := sourceViewFixture(t, nil)
	old := strings.Repeat("界", 2000)
	raw, _ := json.Marshal(map[string]any{"type": "message_start", "message": map[string]any{"role": "assistant", "content": []any{map[string]any{"type": "text", "text": old}}}})
	s.ingest(raw)
	sourceCut(t, s, v, writes)
	sourceSeal(t, v, h)
	page, err := v.History(context.Background(), protocol.ConversationHistoryRequest{ViewID: v.view, RequestID: "p", Op: "initial", Cursor: h.initial})
	if err != nil || len(page.Items) != 1 {
		t.Fatal(page, err)
	}
	Hitem := page.Items[0]
	s.ingest([]byte(`{"type":"message_update","assistantMessageEvent":{"type":"text_delta","contentIndex":0,"delta":"-one"}}`))
	if got := sourceBody(t, v, Hitem); got != old {
		t.Fatal("uncommitted ingress changed H body")
	}
	change, err := v.Next(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	live := change.Update.Upserts[0]
	s.ingest([]byte(`{"type":"message_update","assistantMessageEvent":{"type":"text_delta","contentIndex":0,"delta":"-two"}}`))
	if got := sourceBody(t, v, live); got != old+"-one" {
		t.Fatal("desired replaced last committed body")
	}
	if got := sourceBody(t, v, Hitem); got != old {
		t.Fatal("live changed pinned history body")
	}
}
func TestPiWindowSourceColdToolFinalUpdatesOneProvenNativeCard(t *testing.T) {
	call := map[string]any{"type": "message", "id": "call-entry", "parentId": "", "message": map[string]any{"role": "assistant", "content": []any{map[string]any{"type": "toolCall", "id": "native-call", "name": "bash", "arguments": map[string]string{"command": "real-native-arg"}}}}}
	s, v, h, writes := sourceViewFixture(t, []map[string]any{call})
	sourceCut(t, s, v, writes)
	s.ingest([]byte(`{"type":"message_end","message":{"role":"toolResult","toolCallId":"native-call","toolName":"bash","content":[{"type":"text","text":"authoritative final"}]}}`))
	sourceSeal(t, v, h)
	page, err := v.History(context.Background(), protocol.ConversationHistoryRequest{ViewID: v.view, RequestID: "p", Op: "initial", Cursor: h.initial})
	if err != nil || len(page.Items) != 1 || page.Items[0].ID != nativeIdentity("call-entry\x00"+"0") || page.Items[0].ToolPhase != "succeeded" {
		t.Fatalf("tool duplicated/lost %+v %v", page, err)
	}
	body := sourceBody(t, v, page.Items[0])
	if !strings.Contains(body, "real-native-arg") || !strings.Contains(body, "authoritative final") {
		t.Fatal("combined body lost real args/final", body)
	}
}
func TestPiWindowSourceManyRenderItemsSplitBoundedLiveCommits(t *testing.T) {
	s, v, h, writes := sourceViewFixture(t, nil)
	sourceCut(t, s, v, writes)
	sourceSeal(t, v, h)
	blocks := []any{}
	for i := 0; i < 80; i++ {
		blocks = append(blocks, map[string]string{"type": "text", "text": fmt.Sprint(i) + strings.Repeat("x", 2000)})
	}
	raw, _ := json.Marshal(map[string]any{"type": "message_end", "message": map[string]any{"role": "assistant", "content": blocks}})
	s.ingest(raw)
	seen := map[string]bool{}
	last := v.meta.SnapshotSeq
	for len(seen) < 80 {
		change, err := v.Next(context.Background())
		if err != nil || change.Update == nil {
			t.Fatal(change, err)
		}
		u := change.Update
		encoded, _ := protocol.MarshalFrame(u)
		if len(encoded) > protocol.ConversationLiveBytes || u.BaseSeq != last || u.CommitSeq != last+1 {
			t.Fatal("wire/commit bound", len(encoded), u)
		}
		for _, item := range u.Upserts {
			if seen[item.ID] || item.Revision != u.CommitSeq {
				t.Fatal("duplicate/revision", item)
			}
			seen[item.ID] = true
		}
		last = u.CommitSeq
	}
}
func TestPiWindowSourceGenerationLossWakesWithoutWaitingNativeOrClosingIt(t *testing.T) {
	s, v, h, writes := sourceViewFixture(t, nil)
	sourceCut(t, s, v, writes)
	sourceSeal(t, v, h)
	done := make(chan WindowChange, 1)
	go func() { change, _ := v.Next(context.Background()); done <- change }()
	s.w.setSwitching(true)
	change := <-done
	if v.Valid() || change.ResyncReason == "" || s.ctx.Err() != nil {
		t.Fatal("source retirement did not isolate", change, s.ctx.Err())
	}
}
func TestPiWindowSourceProjectedControlsOnlyReachCommandOwner(t *testing.T) {
	s, v, h, writes := sourceViewFixture(t, nil)
	sourceCut(t, s, v, writes)
	sourceSeal(t, v, h)
	other, err := v.source.newView("other", "other-view", s.w.stream, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	if err := v.Command(context.Background(), json.RawMessage(`{"id":"mine","type":"get_commands"}`)); err != nil {
		t.Fatal(err)
	}
	query := takeCutWrite(t, writes, "get_commands")
	cutReply(s, query, `{"commands":[]}`)
	s.w.respond("unowned", "get_commands", nil, nil)
	change, err := v.Next(context.Background())
	if err != nil || !strings.Contains(string(change.Control), `"id":"mine"`) || len(other.controls) != 0 || len(v.controls) != 0 {
		t.Fatal("control misrouting", change, err)
	}
}

func TestPiWindowSourceLaterLegacyHydrationKeepsNativeGenerationAndPermissions(t *testing.T) {
	s, v, h, writes := sourceViewFixture(t, nil)
	sourceCut(t, s, v, writes)
	sourceSeal(t, v, h)
	s.windowedCold = true
	s.process = bridge.NativeProcess{Provider: "pi", Mode: ModeRPC}
	s.w.windowObservers.Add(1)
	defer s.w.releaseWindowObserver()
	s.ingest([]byte(`{"type":"extension_ui_request","id":"native-choice","method":"confirm","message":"continue?"}`))
	s.w.mu.Lock()
	var token string
	for id := range s.w.interactions {
		token = id
	}
	s.w.mu.Unlock()
	if token == "" {
		t.Fatal("window observer did not count as permission presence")
	}
	gen := s.w.sourceGeneration.Load()
	done := make(chan error, 1)
	go func() { done <- s.ensureLegacyHistory(s.ctx) }()
	query := takeCutWrite(t, writes, "get_messages")
	cutReply(s, query, `{"messages":[{"role":"user","content":"old native history"}]}`)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if !v.Valid() || s.w.sourceGeneration.Load() != gen || s.ctx.Err() != nil {
		t.Fatal("legacy hydration retired window/native")
	}
	s.w.mu.Lock()
	_, pending := s.w.interactions[token]
	s.w.mu.Unlock()
	if !pending {
		t.Fatal("compatibility hydration cancelled a live user decision")
	}
	change, err := v.Next(context.Background())
	if err != nil || !strings.Contains(string(change.Control), token) {
		t.Fatal("sanitized decision missing", change, err)
	}
}
func TestPiWindowSourceOversizedLegacyHistoryIsLocalFailure(t *testing.T) {
	s, v, h, writes := sourceViewFixture(t, nil)
	sourceCut(t, s, v, writes)
	sourceSeal(t, v, h)
	s.windowedCold = true
	s.process = bridge.NativeProcess{Provider: "pi", Mode: ModeRPC}
	s.w.windowObservers.Add(1)
	defer s.w.releaseWindowObserver()
	done := make(chan error, 1)
	go func() { done <- s.ensureLegacyHistory(s.ctx) }()
	query := takeCutWrite(t, writes, "get_messages")
	reader := nativeRecordReader{w: s.w, limit: 256, accept: s.ingest}
	payload := fmt.Sprintf(`{"type":"response","id":%q,"command":"get_messages","success":true,"data":{"messages":["%s"]}}`, query["id"], strings.Repeat("x", 2000)) + "\n"
	if err := reader.feed([]byte(payload)); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != errNativeHistoryLimit {
		t.Fatal("not explicit local native history limit", err)
	}
	if !v.Valid() || s.ctx.Err() != nil || s.legacyHydrated {
		t.Fatal("failed legacy replay killed healthy window/source")
	}
}
