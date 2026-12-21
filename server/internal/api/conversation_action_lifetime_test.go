package api

import (
	"context"
	"encoding/json"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/agentmirror/agentmirror/internal/discovery"
	"github.com/agentmirror/agentmirror/internal/guirpc"
	"github.com/agentmirror/agentmirror/internal/protocol"
)

// Routing/lifetime fixture only; the adjacent native test proves real Pi ownership.
type actionWindowConversations struct {
	*fakeWindowConversations
	call func(context.Context) error
}

func (f *actionWindowConversations) ListSessions(ctx context.Context, _ discovery.Pane) ([]guirpc.SessionInfo, error) {
	return nil, f.call(ctx)
}
func (f *actionWindowConversations) ResumeSession(ctx context.Context, _ discovery.Pane, _ string, _ bool) (map[string]any, error) {
	return nil, f.call(ctx)
}
func (f *actionWindowConversations) OperateSession(ctx context.Context, _ discovery.Pane, _ map[string]json.RawMessage) (map[string]any, error) {
	return nil, f.call(ctx)
}

func actionLifetimeEnv(t *testing.T, call func(context.Context) error) (*wsEnv, *fakeConversationWindow, string) {
	t.Helper()
	f := &actionWindowConversations{fakeWindowConversations: &fakeWindowConversations{fakeConversations: &fakeConversations{workers: map[string]*fakeWorker{}}, opened: make(chan *fakeConversationWindow, 1)}, call: call}
	pane := discovery.Pane{Socket: "/synthetic/action.sock", PaneID: "%3", CWD: "/work/actions", Command: "pi", Width: 80, Height: 24}
	ref := sessionRef(pane)
	startFakeWorker(t, f.fakeConversations, ref)
	e := startWS(t, Options{Token: "test-token", Discoverer: scriptedDiscoverer{model: &discovery.Model{Workspaces: []discovery.Workspace{{CWD: pane.CWD, Panes: []discovery.Pane{pane}}}}}, ListInterval: time.Hour, ConversationBridge: f})
	sendRawControl(t, e, `{"v":1,"type":"auth","payload":{"token":"test-token","capabilities":["conversation_v1","conversation_window_v1"]}}`)
	e.sendFrame(&protocol.List{ReqID: 1})
	readUntil[protocol.Listing](t, e)
	e.sendFrame(&protocol.ConversationSubscribe{Ref: ref, HistoryMode: "windowed"})
	readUntil[protocol.ConversationReady](t, e)
	return e, <-f.opened, ref
}

func TestConversationSessionActionSurvivesOwnViewRetirementButRejectsQueuedStaleWork(t *testing.T) {
	for _, kind := range []string{"list_sessions", "resume_session", "fork_points", "fork_session", "clone_session", "rename_session", "new_session"} {
		t.Run(kind, func(t *testing.T) {
			entered := make(chan context.Context, 2)
			release := make(chan struct{})
			var once sync.Once
			defer once.Do(func() { close(release) })
			var calls atomic.Int32
			e, window, ref := actionLifetimeEnv(t, func(ctx context.Context) error {
				calls.Add(1)
				entered <- ctx
				select {
				case <-release:
					return ctx.Err()
				case <-ctx.Done():
					return ctx.Err()
				}
			})
			raw, _ := json.Marshal(map[string]any{"type": kind, "sessionId": "selected", "pointId": "0123456789abcdef0123456789abcdef", "name": "title"})
			e.sendFrame(&protocol.ConversationCommand{Ref: ref, ID: "admitted", Command: raw})
			var operation context.Context
			select {
			case operation = <-entered:
			case <-time.After(time.Second):
				t.Fatal("action not admitted")
			}
			// The queued request retains the old observer, even if a new view later exists.
			e.sendFrame(&protocol.ConversationCommand{Ref: ref, ID: "stale", Command: raw})
			e.sendFrame(&protocol.List{ReqID: 42})
			readUntil[protocol.Listing](t, e)
			window.changes <- guirpc.WindowChange{ResyncReason: "source_changed"}
			select {
			case <-window.closed:
			case <-time.After(time.Second):
				t.Fatal("old window not retired")
			}
			// context.AfterFunc cancellation is asynchronous; keep work in flight
			// long enough to observe it rather than racing a quick fake receipt.
			select {
			case <-operation.Done():
				t.Fatal("self-retirement canceled admitted action")
			case <-time.After(100 * time.Millisecond):
			}
			e.sendFrame(&protocol.ConversationSubscribe{Ref: ref, HistoryMode: "windowed"})
			if replacement := readUntil[protocol.ConversationReady](t, e); replacement.ViewID == window.view {
				t.Fatal("observer was not replaced")
			}
			once.Do(func() { close(release) })
			seen := map[string]bool{}
			for len(seen) < 2 {
				event := readUntil[protocol.ConversationEvent](t, e)
				var response struct {
					ID      string `json:"id"`
					Success bool   `json:"success"`
				}
				if json.Unmarshal(event.Event, &response) != nil {
					t.Fatal("invalid receipt")
				}
				if response.ID == "admitted" {
					if !response.Success {
						t.Fatal("admitted action failed")
					}
					seen[response.ID] = true
				}
				if response.ID == "stale" {
					if response.Success {
						t.Fatal("retired view authorized queued action")
					}
					seen[response.ID] = true
				}
			}
			if calls.Load() != 1 {
				t.Fatal("stale work reached native operation")
			}
		})
	}
}

func TestConversationSessionActionStillCancelsOnPhysicalDisconnect(t *testing.T) {
	entered := make(chan context.Context, 1)
	finished := make(chan struct{})
	e, _, ref := actionLifetimeEnv(t, func(ctx context.Context) error { entered <- ctx; <-ctx.Done(); close(finished); return ctx.Err() })
	e.sendFrame(&protocol.ConversationCommand{Ref: ref, ID: "disconnect", Command: json.RawMessage(`{"type":"new_session"}`)})
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("action not admitted")
	}
	e.conn.CloseNow()
	select {
	case <-finished:
	case <-time.After(time.Second):
		t.Fatal("physical disconnect left native action alive")
	}
}
