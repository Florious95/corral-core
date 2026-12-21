package api

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/agentmirror/agentmirror/internal/protocol"
)

func takeCommandSignal(t *testing.T, ch <-chan string, want string) {
	t.Helper()
	select {
	case got := <-ch:
		if got != want {
			t.Fatalf("got=%q want=%q", got, want)
		}
	case <-time.After(time.Second):
		t.Fatal("command did not complete", want)
	}
}
func TestConversationCommandLaneSerializesRefAndAllowsBoundedUrgentPreemption(t *testing.T) {
	q := newConversationCommandLanes(context.Background())
	defer q.stop()
	started := make(chan string, 4)
	release := make(chan struct{})
	if !q.enqueue("a", 100, false, func(context.Context) { started <- "first"; <-release }) {
		t.Fatal("first rejected")
	}
	takeCommandSignal(t, started, "first")
	if !q.enqueue("a", 200, false, func(context.Context) { started <- "second" }) {
		t.Fatal("second rejected")
	}
	select {
	case got := <-started:
		t.Fatal("ordinary command overtook", got)
	default:
	}
	if !q.enqueue("a", 50, true, func(context.Context) { started <- "decision" }) {
		t.Fatal("urgent rejected")
	}
	takeCommandSignal(t, started, "decision")
	if !q.enqueue("b", 50, false, func(context.Context) { started <- "other" }) {
		t.Fatal("other ref rejected")
	}
	takeCommandSignal(t, started, "other")
	close(release)
	takeCommandSignal(t, started, "second")
	q.workers.Wait()
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.count != 0 || q.bytes != 0 || len(q.refs) != 0 || len(q.lanes) != 0 {
		t.Fatal("idle lane/credit leaked")
	}
}
func TestConversationCommandLaneCountsInflightAndDropsCancelledPendingWithoutReplay(t *testing.T) {
	q := newConversationCommandLanes(context.Background())
	started := make(chan string, 1)
	if !q.enqueue("a", 100, false, func(ctx context.Context) { started <- "head"; <-ctx.Done() }) {
		t.Fatal("head rejected")
	}
	takeCommandSignal(t, started, "head")
	for i := 1; i < conversationCommandCount; i++ {
		if !q.enqueue("a", 100, false, func(context.Context) { t.Error("cancelled pending input replayed") }) {
			t.Fatal(i)
		}
	}
	if q.enqueue("a", 1, false, func(context.Context) {}) {
		t.Fatal("inflight not included in 32 request bound")
	}
	q.mu.Lock()
	count, bytes := q.count, q.bytes
	q.mu.Unlock()
	if count != 32 || bytes != 3200 {
		t.Fatal(count, bytes)
	}
	refs := q.stop()
	if len(refs) != 1 || refs[0] != "a" {
		t.Fatal(refs)
	}
	q.workers.Wait()
	if q.enqueue("a", 1, false, func(context.Context) {}) {
		t.Fatal("retired GUI admitted input")
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.count != 0 || q.bytes != 0 {
		t.Fatal("cancel leaked charge")
	}
}
func TestConversationCommandLaneBytesAndRefBoundsIncludeRunningWork(t *testing.T) {
	q := newConversationCommandLanes(context.Background())
	defer q.stop()
	for i := 0; i < 8; i++ {
		if !q.enqueue(fmt.Sprint(i), conversationCommandBytes/8, false, func(ctx context.Context) { <-ctx.Done() }) {
			t.Fatal(i)
		}
	}
	if q.enqueue("new-ref", 1, false, func(context.Context) {}) || q.enqueue("0", 1, false, func(context.Context) {}) {
		t.Fatal("bytes/refs exceeded")
	}
	q.stop()
	q.workers.Wait()
}
func TestConversationCommandControlOverflowOnlyRetiresGUIPlane(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	subctx, subcancel := context.WithCancel(ctx)
	c := &wsConn{s: &Server{}, ctx: ctx, cancel: cancel, convSubs: map[string]*conversationSub{"r": {ref: "r", ctx: subctx, cancel: subcancel}}, sendCh: make(chan wsMsg, 1), guiControlCh: make(chan wsMsg, 16), guiTerminalCh: make(chan wsMsg, 16)}
	for i := 0; i < 16; i++ {
		if !c.sendGUIControl(&protocol.ConversationEvent{Ref: "r", Event: json.RawMessage(`{"type":"response","id":"small"}`)}) {
			t.Fatal(i)
		}
	}
	returned := make(chan string, 1)
	go func() {
		c.sendGUIControl(&protocol.ConversationEvent{Ref: "r", Event: json.RawMessage(`{"type":"response","id":"overflow"}`)})
		returned <- "returned"
	}()
	takeCommandSignal(t, returned, "returned")
	if ctx.Err() != nil || subctx.Err() == nil || !c.guiAborted.Load() {
		t.Fatal("control overflow closed healthy WS or left GUI alive")
	}
	if len(c.guiTerminalCh) != 1 {
		t.Fatal("no bounded visible GUI-only terminal notice")
	}
	var terminal wsMsg
	select {
	case terminal = <-c.guiTerminalCh:
	default:
		t.Fatal("missing terminal")
	}
	if !strings.Contains(string(terminal.data), `"conversation_closed"`) || !strings.Contains(string(terminal.data), `"ref":"r"`) {
		t.Fatal(string(terminal.data))
	}
	_, bytes, count := c.convCredit.usage()
	if bytes > 64<<10 || count != 17 {
		t.Fatal("shared normal+terminal credit exceeded", bytes, count)
	}
	c.dequeuedGUI(terminal)
	terminal.guiCredit.written(false)
	for len(c.guiControlCh) > 0 {
		m := <-c.guiControlCh
		c.dequeuedGUI(m)
		m.guiCredit.written(false)
	}
	_, bytes, count = c.convCredit.usage()
	if bytes != 0 || count != 0 {
		t.Fatal("control credit leaked")
	}
	if c.commandLanes().enqueue("r", 1, false, func(context.Context) { t.Error("retired plane admitted native input") }) {
		t.Fatal("late actor creation bypassed GUI retirement")
	}
}

func TestConversationCommandOversizeOwnedCatalogFailsLocallyWithoutPoisoningGUI(t *testing.T) {
	catalog, _ := json.Marshal([]string{strings.Repeat("catalog-row", 3000)})
	response, _ := json.Marshal(map[string]any{"type": "response", "id": "request1", "command": "list_sessions", "success": true, "data": map[string]any{"sessions": json.RawMessage(catalog)}})
	for name, frame := range map[string]protocol.Typed{
		"explicit": &protocol.ConversationSessions{ReqID: 85, Ref: "r", OK: true, Sessions: catalog},
		"command":  &protocol.ConversationEvent{Ref: "r", Event: response},
	} {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			c := &wsConn{ctx: ctx, cancel: cancel, guiControlCh: make(chan wsMsg, 1)}
			if !c.sendGUIControl(frame) || c.guiAborted.Load() || ctx.Err() != nil {
				t.Fatal("oversize owned readonly result poisoned GUI instead of a correlated local failure")
			}
			m := <-c.guiControlCh
			if len(m.data) > protocol.ConversationLiveBytes || !strings.Contains(string(m.data), "false") || strings.Contains(string(m.data), "catalog-row") {
				t.Fatalf("not a bounded failure: bytes=%d", len(m.data))
			}
			if name == "command" && !strings.Contains(string(m.data), `"id":"request1"`) || name == "explicit" && !strings.Contains(string(m.data), `"req_id":85`) {
				t.Fatal("lost request correlation", string(m.data))
			}
			c.dequeuedGUI(m)
			m.guiCredit.written(false)
		})
	}
}

type actorTestWindow struct {
	fakeConversationWindow
	started chan string
	release chan struct{}
}

func (w *actorTestWindow) Command(ctx context.Context, raw json.RawMessage) error {
	var cmd struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(raw, &cmd)
	w.started <- cmd.ID
	if cmd.ID == "first" {
		select {
		case <-w.release:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return nil
}
func TestConversationCommandReaderReturnsBeforeNativeWorkAndMaintainsOrder(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	w := &actorTestWindow{fakeConversationWindow: fakeConversationWindow{closed: make(chan struct{})}, started: make(chan string, 4), release: make(chan struct{})}
	sub := &conversationSub{ref: "r", ctx: ctx, cancel: cancel, viewID: "view", window: w}
	c := &wsConn{s: &Server{maxInput: 64 << 10}, ctx: ctx, cancel: cancel, convSubs: map[string]*conversationSub{"r": sub}, sendCh: make(chan wsMsg, 1), guiControlCh: make(chan wsMsg, 16), guiTerminalCh: make(chan wsMsg, 16)}
	c.handleConversationCommand(protocol.ConversationCommand{Ref: "r", ID: "first", Command: json.RawMessage(`{"type":"prompt","message":"one"}`)})
	takeCommandSignal(t, w.started, "first")
	c.handleConversationCommand(protocol.ConversationCommand{Ref: "r", ID: "second", Command: json.RawMessage(`{"type":"prompt","message":"two"}`)})
	select {
	case got := <-w.started:
		t.Fatal("second overtook native operation", got)
	default:
	}
	c.handleConversationCommand(protocol.ConversationCommand{Ref: "r", ID: "abort", Command: json.RawMessage(`{"type":"abort"}`)})
	takeCommandSignal(t, w.started, "abort")
	close(w.release)
	takeCommandSignal(t, w.started, "second")
	c.commandLanes().workers.Wait()
}
