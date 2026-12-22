package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/agentmirror/agentmirror/internal/discovery"
	"github.com/agentmirror/agentmirror/internal/guirpc"
	"github.com/agentmirror/agentmirror/internal/protocol"
)

// This is explicitly a routing/credit fixture, not proof of real Pi's capture fence.
type fakeWindowConversations struct {
	*fakeConversations
	opened      chan *fakeConversationWindow
	openFailure string
}

func (f *fakeWindowConversations) OpenWindow(_ context.Context, _ discovery.Pane, view string) (guirpc.ConversationWindow, error) {
	f.mu.Lock()
	fail := f.openFailure
	f.mu.Unlock()
	if fail != "" && fail != "invalid" {
		if fail == protocol.ConversationExited {
			f.Close()
		}
		return nil, guirpc.HistoryError("source_unavailable")
	}
	w := &fakeConversationWindow{view: view, changes: make(chan guirpc.WindowChange, 16), closed: make(chan struct{})}
	if fail == "invalid" {
		w.Close()
	}
	f.opened <- w
	return w, nil
}

type fakeConversationWindow struct {
	view      string
	changes   chan guirpc.WindowChange
	closed    chan struct{}
	once      sync.Once
	last      atomic.Uint64
	historyMu sync.Mutex
	history   func(context.Context, protocol.ConversationHistoryRequest) (protocol.ConversationHistoryPage, error)
}

func (w *fakeConversationWindow) Ready() guirpc.WindowReady {
	return guirpc.WindowReady{SessionID: "real-fixture-session", SourceEpoch: "epoch-1", SnapshotSeq: 7, WindowToken: "initial-token", HistorySupport: "complete", Mode: "rpc"}
}
func (w *fakeConversationWindow) Valid() bool {
	select {
	case <-w.closed:
		return false
	default:
		return true
	}
}
func (w *fakeConversationWindow) Close() { w.once.Do(func() { close(w.closed) }) }
func (w *fakeConversationWindow) Next(ctx context.Context) (guirpc.WindowChange, error) {
	select {
	case change := <-w.changes:
		if change.Update != nil {
			w.last.Store(change.Update.CommitSeq)
		}
		return change, nil
	case <-w.closed:
		return guirpc.WindowChange{}, io.EOF
	case <-ctx.Done():
		return guirpc.WindowChange{}, ctx.Err()
	}
}
func (w *fakeConversationWindow) Command(context.Context, json.RawMessage) error { return nil }
func (w *fakeConversationWindow) Applied(epoch string, seq uint64) error {
	if epoch != "epoch-1" || seq > w.last.Load() && seq != 7 {
		return errors.New("invalid ACK")
	}
	return nil
}
func (w *fakeConversationWindow) History(ctx context.Context, req protocol.ConversationHistoryRequest) (protocol.ConversationHistoryPage, error) {
	w.historyMu.Lock()
	history := w.history
	w.historyMu.Unlock()
	if history != nil {
		return history(ctx, req)
	}
	return protocol.ConversationHistoryPage{ViewID: w.view, SourceEpoch: "epoch-1", SnapshotSeq: 7, HistorySupport: "complete",
		Items: []protocol.ConversationHistoryItem{{ID: "native-newest", Revision: 7, OrderKey: "00009", Kind: "user", Summary: "newest", BodyState: "complete"}}}, nil
}
func windowEnv(t *testing.T) (*wsEnv, *fakeWindowConversations, string) {
	t.Helper()
	transport := &fakeWindowConversations{fakeConversations: &fakeConversations{workers: map[string]*fakeWorker{}}, opened: make(chan *fakeConversationWindow, 8)}
	pane := discovery.Pane{Socket: "/synthetic/window.sock", PaneID: "%3", CWD: "/work/p", Command: "pi", Width: 80, Height: 24}
	ref := sessionRef(pane)
	startFakeWorker(t, transport.fakeConversations, ref)
	e := startWS(t, Options{Token: "test-token", Discoverer: scriptedDiscoverer{model: &discovery.Model{Workspaces: []discovery.Workspace{{CWD: pane.CWD, Panes: []discovery.Pane{pane}}}}}, ListInterval: time.Hour, ConversationBridge: transport})
	ack := sendRawControl(t, e, `{"v":1,"type":"auth","payload":{"token":"test-token","capabilities":["conversation_v1","conversation_window_v1"]}}`)
	if !strings.Contains(string(ack.Payload), `"conversation_window_v1"`) {
		t.Fatalf("window cap absent: %s", ack.Payload)
	}
	return e, transport, ref
}
func windowHistoryRequest(t *testing.T, e *wsEnv, ready protocol.ConversationReady, ref, op string) (*http.Response, []byte) {
	t.Helper()
	body, _ := json.Marshal(protocol.ConversationHistoryRequest{Ref: ref, ViewID: ready.ViewID, RequestID: "r1", Op: op, Cursor: ready.WindowToken})
	request, _ := http.NewRequest(http.MethodPost, e.hsrv.URL+"/conversation/history", bytes.NewReader(body))
	request.Header.Set("Authorization", "Bearer test-token")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := io.ReadAll(response.Body)
	response.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	return response, raw
}
func TestWindowOpenFailureDistinguishesLiveBridgeFromExit(t *testing.T) {
	for _, fail := range []string{protocol.ConversationLost, protocol.ConversationExited, "invalid"} {
		t.Run(fail, func(t *testing.T) {
			want := protocol.ConversationLost
			if fail == protocol.ConversationExited {
				want = protocol.ConversationExited
			}
			e, f, ref := windowEnv(t)
			f.mu.Lock()
			f.openFailure = fail
			f.mu.Unlock()
			e.sendFrame(&protocol.ConversationSubscribe{Ref: ref, HistoryMode: "windowed"})
			if got := readUntil[protocol.ConversationClosed](t, e).Reason; got != want {
				t.Fatalf("reason = %q, want %q", got, want)
			}
		})
	}
}

func TestConversationWindowReadyHTTPAndLiveOnly(t *testing.T) {
	e, f, ref := windowEnv(t)
	e.sendFrame(&protocol.ConversationSubscribe{Ref: ref, HistoryMode: "windowed"})
	ready := readUntil[protocol.ConversationReady](t, e)
	window := <-f.opened
	if ready.HistoryMode != "windowed" || ready.SessionID != "real-fixture-session" || ready.SnapshotSeq == nil || *ready.SnapshotSeq != 7 || ready.ViewID == "" || ready.Validate() != nil {
		t.Fatalf("ready %+v", ready)
	}
	response, raw := windowHistoryRequest(t, e, ready, ref, "initial")
	if response.StatusCode != 200 || len(raw) > 64<<10 {
		t.Fatalf("history %d: %s", response.StatusCode, raw)
	}
	var page protocol.ConversationHistoryPage
	if json.Unmarshal(raw, &page) != nil || len(page.Items) != 1 || page.Items[0].ID != "native-newest" {
		t.Fatal(string(raw))
	}
	window.changes <- guirpc.WindowChange{Update: &protocol.ConversationUpdate{BaseSeq: 7, CommitSeq: 8, Upserts: []protocol.ConversationHistoryItem{{ID: "native-live", Revision: 8, OrderKey: "00010", Kind: "assistant", Summary: "live", BodyState: "complete"}}}}
	update := readUntil[protocol.ConversationUpdate](t, e)
	if update.ViewID != ready.ViewID || update.SourceEpoch != ready.SourceEpoch || update.BaseSeq != 7 || update.CommitSeq != 8 {
		t.Fatalf("update %+v", update)
	}
	e.sendFrame(&protocol.ConversationApplied{Ref: ref, ViewID: ready.ViewID, SourceEpoch: ready.SourceEpoch, CommitSeq: 8})
	f.mu.Lock()
	worker := f.workers[ref]
	f.mu.Unlock()
	if len(worker.hellos) != 0 {
		t.Fatal("window subscribe opened legacy replay channel")
	}
	e.sendFrame(&protocol.ConversationUnsubscribe{Ref: ref})
	select {
	case <-window.closed:
	case <-time.After(time.Second):
		t.Fatal("observer leak")
	}
	response, _ = windowHistoryRequest(t, e, ready, ref, "initial")
	if response.StatusCode != http.StatusConflict {
		t.Fatal(response.StatusCode)
	}
}
func TestConversationWindowPageFailureAndDelayDoNotBlockPong(t *testing.T) {
	e, f, ref := windowEnv(t)
	e.sendFrame(&protocol.ConversationSubscribe{Ref: ref, HistoryMode: "windowed"})
	ready := readUntil[protocol.ConversationReady](t, e)
	window := <-f.opened
	entered, release := make(chan struct{}), make(chan struct{})
	// Set before the first HTTP request, while Next is independently waiting.
	window.historyMu.Lock()
	window.history = func(ctx context.Context, _ protocol.ConversationHistoryRequest) (protocol.ConversationHistoryPage, error) {
		close(entered)
		select {
		case <-release:
			return protocol.ConversationHistoryPage{}, guirpc.HistoryError("source_unavailable")
		case <-ctx.Done():
			return protocol.ConversationHistoryPage{}, ctx.Err()
		}
	}
	window.historyMu.Unlock()
	done := make(chan int, 1)
	go func() { response, _ := windowHistoryRequest(t, e, ready, ref, "initial"); done <- response.StatusCode }()
	<-entered
	readCtx, cancelRead := context.WithCancel(context.Background())
	defer cancelRead()
	readDone := make(chan struct{})
	go func() { defer close(readDone); _, _, _ = e.conn.Read(readCtx) }()
	for i := 0; i < 3; i++ {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		err := e.conn.Ping(ctx)
		cancel()
		if err != nil {
			t.Fatal(err)
		}
	}
	close(release)
	if status := <-done; status != http.StatusConflict {
		t.Fatal(status)
	}
	if !window.Valid() {
		t.Fatal("HTTP failure retired a healthy GUI/WS")
	}
	cancelRead()
	<-readDone
}
func TestConversationWindowOversizeOrGapIsScopedResync(t *testing.T) {
	for _, oversize := range []bool{false, true} {
		t.Run(map[bool]string{false: "gap", true: "oversize"}[oversize], func(t *testing.T) {
			e, f, ref := windowEnv(t)
			e.sendFrame(&protocol.ConversationSubscribe{Ref: ref, HistoryMode: "windowed"})
			ready := readUntil[protocol.ConversationReady](t, e)
			window := <-f.opened
			update := &protocol.ConversationUpdate{BaseSeq: 6, CommitSeq: 8}
			if oversize {
				update.BaseSeq = 7
				update.Upserts = []protocol.ConversationHistoryItem{{ID: "giant", Summary: strings.Repeat("x", 20<<10)}}
			}
			window.changes <- guirpc.WindowChange{Update: update}
			resync := readUntil[protocol.ConversationResync](t, e)
			if resync.ViewID != ready.ViewID || resync.SourceEpoch != ready.SourceEpoch {
				t.Fatalf("unfenced resync %+v", resync)
			}
			select {
			case <-window.closed:
			case <-time.After(time.Second):
				t.Fatal("view remained active")
			}
			// A new view on the same physical WS remains usable; no reconnect/native stop.
			e.sendFrame(&protocol.ConversationSubscribe{Ref: ref, HistoryMode: "windowed"})
			fresh := readUntil[protocol.ConversationReady](t, e)
			if fresh.ViewID == ready.ViewID {
				t.Fatal("view ID reused")
			}
		})
	}
}
