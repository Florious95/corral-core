package api

import (
	"bufio"
	"context"
	"encoding/json"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/agentmirror/agentmirror/internal/discovery"
	"github.com/agentmirror/agentmirror/internal/guirpc"
	"github.com/agentmirror/agentmirror/internal/protocol"
)

// A pane whose foreground switches between the agent's TUI and its structured
// agent. Routing fixture only; real Pi/Grok replacement is guirpc's live test.
type fakeModeConversations struct {
	*fakeConversations
	mu       sync.Mutex
	mode     string
	hellos   chan guirpc.Hello
	streams  chan net.Conn
	switches chan string
	windows  chan *fakeConversationWindow
	opening  chan struct{} // when set, OpenWindow waits for it: the window is still opening
}

func (f *fakeModeConversations) current() string { f.mu.Lock(); defer f.mu.Unlock(); return f.mode }

func (f *fakeModeConversations) DetectMode(ctx context.Context, p discovery.Pane) (string, string) {
	return f.Detect(ctx, p), f.current()
}
func (f *fakeModeConversations) OpenWindow(ctx context.Context, _ discovery.Pane, view string) (guirpc.ConversationWindow, error) {
	f.mu.Lock()
	opening := f.opening
	f.mu.Unlock()
	if opening != nil {
		select {
		case <-opening:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	if f.current() == guirpc.ModeTUI {
		return nil, guirpc.ErrTerminalMode
	}
	w := &fakeConversationWindow{view: view, changes: make(chan guirpc.WindowChange, 16), closed: make(chan struct{})}
	f.windows <- w
	return w, nil
}
func (f *fakeModeConversations) Open(_ context.Context, _ discovery.Pane) (net.Conn, error) {
	client, server := net.Pipe()
	go func() {
		scan := bufio.NewScanner(server)
		if !scan.Scan() {
			server.Close()
			return
		}
		var hello guirpc.Hello
		json.Unmarshal(scan.Bytes(), &hello)
		f.hellos <- hello
		ready, _ := json.Marshal(guirpc.Ready{Type: "ready", Stream: "s1", HeadSeq: 9, Reset: hello.Tail, Now: 1, Mode: f.current()})
		if _, err := server.Write(append(ready, '\n')); err != nil {
			return
		}
		f.streams <- server
		for scan.Scan() {
		}
	}()
	return client, nil
}
func (f *fakeModeConversations) SwitchConversation(_ context.Context, _ discovery.Pane, mode string, force bool) (map[string]any, error) {
	f.switches <- mode
	f.mu.Lock()
	f.mode = mode
	f.mu.Unlock()
	return map[string]any{"mode": mode}, nil
}

func modeEnv(t *testing.T, mode string) (*wsEnv, *fakeModeConversations, string) {
	t.Helper()
	transport := &fakeModeConversations{fakeConversations: &fakeConversations{workers: map[string]*fakeWorker{}}, mode: mode,
		hellos: make(chan guirpc.Hello, 4), streams: make(chan net.Conn, 4), switches: make(chan string, 4), windows: make(chan *fakeConversationWindow, 4)}
	pane := discovery.Pane{Socket: "/synthetic/mode.sock", PaneID: "%4", CWD: "/work/p", Command: "pi", Width: 80, Height: 24}
	ref := sessionRef(pane)
	startFakeWorker(t, transport.fakeConversations, ref)
	e := startWS(t, Options{Token: "test-token", Discoverer: scriptedDiscoverer{model: &discovery.Model{Workspaces: []discovery.Workspace{{CWD: pane.CWD, Panes: []discovery.Pane{pane}}}}}, ListInterval: time.Hour, ConversationBridge: transport})
	ack := sendRawControl(t, e, `{"v":1,"type":"auth","payload":{"token":"test-token","capabilities":["conversation_v1","conversation_window_v1"]}}`)
	if !strings.Contains(string(ack.Payload), `"conversation_window_v1"`) {
		t.Fatalf("window cap absent: %s", ack.Payload)
	}
	return e, transport, ref
}

func TestListingTellsTheClientWhichSurfaceThePaneHolds(t *testing.T) {
	e, _, _ := modeEnv(t, guirpc.ModeTUI)
	e.sendFrame(&protocol.List{ReqID: 1})
	session := readUntil[protocol.Listing](t, e).Workspaces[0].Sessions[0]
	if !session.Conversation || session.ConversationMode != guirpc.ModeTUI {
		t.Fatalf("terminal pane must be a conversation in mode tui: %+v", session)
	}
}

func TestTerminalPaneConvertsToTheStructuredAgentAndBack(t *testing.T) {
	e, f, ref := modeEnv(t, guirpc.ModeTUI)
	// A windowed subscriber on a terminal UI gets a live-only plain stream, not an error.
	e.sendFrame(&protocol.ConversationSubscribe{Ref: ref, HistoryMode: "windowed"})
	ready := readUntil[protocol.ConversationReady](t, e)
	if ready.HistoryMode != "" || ready.Mode != guirpc.ModeTUI || !ready.Reset {
		t.Fatalf("terminal ready = %+v", ready)
	}
	if hello := <-f.hellos; !hello.Tail {
		t.Fatalf("terminal stream must not replay history: %+v", hello)
	}
	stream := <-f.streams
	// The API answers switch_mode itself, view-less, after the switch settles.
	e.sendFrame(&protocol.ConversationCommand{Ref: ref, ID: "m1", Command: json.RawMessage(`{"type":"switch_mode","mode":"rpc","force":false}`)})
	if got := <-f.switches; got != guirpc.ModeRPC {
		t.Fatalf("switch target = %q", got)
	}
	reply := readUntil[protocol.ConversationEvent](t, e)
	if reply.ViewID != "" || !strings.Contains(string(reply.Event), `"id":"m1"`) || !strings.Contains(string(reply.Event), `"success":true`) || !strings.Contains(string(reply.Event), `"command":"switch_mode"`) {
		t.Fatalf("switch reply = %+v %s", reply, reply.Event)
	}
	// Leaving the TUI ends the terminal stream with lost, so the client re-subscribes for a window.
	stream.Write([]byte(`{"seq":10,"ts":2,"event":{"type":"worker_mode","mode":"rpc"}}` + "\n"))
	if closed := readUntil[protocol.ConversationClosed](t, e); closed.Reason != protocol.ConversationLost {
		t.Fatalf("closed = %+v", closed)
	}
	e.sendFrame(&protocol.ConversationSubscribe{Ref: ref, HistoryMode: "windowed"})
	window := readUntil[protocol.ConversationReady](t, e)
	if window.HistoryMode != "windowed" || window.Mode != guirpc.ModeRPC {
		t.Fatalf("window ready = %+v", window)
	}
	<-f.windows
	// And back: the window's own retirement cannot carry the answer; the API does.
	e.sendFrame(&protocol.ConversationCommand{Ref: ref, ID: "m2", Command: json.RawMessage(`{"type":"switch_mode","mode":"tui","force":true}`)})
	if got := <-f.switches; got != guirpc.ModeTUI {
		t.Fatalf("switch target = %q", got)
	}
	back := readUntil[protocol.ConversationEvent](t, e)
	if back.ViewID != "" || !strings.Contains(string(back.Event), `"id":"m2"`) || !strings.Contains(string(back.Event), `"mode":"tui"`) {
		t.Fatalf("switch back reply = %+v %s", back, back.Event)
	}
}

// Issue #94: re-entering a converted pane subscribes and switches at once. The switch acts on
// the pane, not on the window that is still opening, so it runs instead of being refused as
// unsubmitted input.
func TestSwitchDoesNotWaitForTheWindowStillOpening(t *testing.T) {
	e, f, ref := modeEnv(t, guirpc.ModeRPC)
	opening := make(chan struct{})
	f.mu.Lock()
	f.opening = opening
	f.mu.Unlock()
	e.sendFrame(&protocol.ConversationSubscribe{Ref: ref, HistoryMode: "windowed"})
	e.sendFrame(&protocol.ConversationCommand{Ref: ref, ID: "m1", Command: json.RawMessage(`{"type":"switch_mode","mode":"tui","force":false}`)})
	select {
	case got := <-f.switches:
		if got != guirpc.ModeTUI {
			t.Fatalf("switch target = %q", got)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("switch waited for the window or was refused")
	}
	reply := readUntil[protocol.ConversationEvent](t, e)
	if reply.ViewID != "" || !strings.Contains(string(reply.Event), `"id":"m1"`) || !strings.Contains(string(reply.Event), `"success":true`) {
		t.Fatalf("switch reply = %+v %s", reply, reply.Event)
	}
	close(opening)
}

// Input still needs the window: a prompt before it opens is refused, never sent blind.
func TestInputBeforeTheWindowOpensIsRefused(t *testing.T) {
	e, f, ref := modeEnv(t, guirpc.ModeRPC)
	opening := make(chan struct{})
	defer close(opening)
	f.mu.Lock()
	f.opening = opening
	f.mu.Unlock()
	e.sendFrame(&protocol.ConversationSubscribe{Ref: ref, HistoryMode: "windowed"})
	e.sendFrame(&protocol.ConversationCommand{Ref: ref, ID: "p1", Command: json.RawMessage(`{"type":"prompt","message":"hi"}`)})
	reply := readUntil[protocol.ConversationEvent](t, e)
	if !strings.Contains(string(reply.Event), `"id":"p1"`) || !strings.Contains(string(reply.Event), "window is not ready") {
		t.Fatalf("prompt reply = %+v %s", reply, reply.Event)
	}
}
