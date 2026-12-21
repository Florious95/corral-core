package guirpc

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/agentmirror/agentmirror/internal/bridge"
	"github.com/agentmirror/agentmirror/internal/discovery"
)

func retainedTUI(m *Manager, ref, cwd string, created time.Time) *session {
	ctx, cancel := context.WithCancel(m.ctx)
	s := &session{ctx: ctx, cancel: cancel, pane: discovery.Pane{CWD: cwd}, created: created, ready: make(chan struct{}), done: make(chan struct{}), w: newWorker(nil)}
	s.w.setMode(ModeTUI)
	close(s.ready)
	m.sessions[ref] = s
	go func() { <-ctx.Done(); s.w.shutdown(); close(s.done) }()
	return s
}

func TestPruneReleasesClosedTUIBridgeCapacityAndCompletesCleanup(t *testing.T) {
	m := NewManager()
	defer m.Close()
	before := time.Unix(200, 0)
	var retired []*session
	for i := 0; i < maxBridges; i++ {
		retired = append(retired, retainedTUI(m, fmt.Sprint(i), "/one", before.Add(-time.Second)))
	}
	m.Prune("", before, map[string]struct{}{})
	if len(m.sessions) != 0 {
		t.Fatal("closed TUI refs still consume bridge capacity")
	}
	for _, s := range retired {
		if s.ctx.Err() == nil {
			t.Fatal("retired session is still live")
		}
		select {
		case <-s.done:
		default:
			t.Fatal("retirement returned before cleanup")
		}
	}
}

func TestPruneHonorsScopeLiveRefsAndInventoryCutoff(t *testing.T) {
	m := NewManager()
	defer m.Close()
	before := time.Unix(200, 0)
	retainedTUI(m, "gone", "/one", before.Add(-time.Second))
	retainedTUI(m, "live", "/one", before.Add(-time.Second))
	retainedTUI(m, "other-workspace", "/two", before.Add(-time.Second))
	retainedTUI(m, "newer-than-scan", "/one", before.Add(time.Second))
	m.Prune("/one", before, map[string]struct{}{"live": {}})
	for _, ref := range []string{"live", "other-workspace", "newer-than-scan"} {
		if !m.Available(ref) {
			t.Fatalf("prune canceled protected ref %s", ref)
		}
	}
	if m.Available("gone") {
		t.Fatal("prune kept missing scoped ref")
	}
}

// Block the real SwitchConversation immediately after it publishes the switch,
// before native I/O. Even its error path must retire the fence, but not let
// a late inventory from the handoff window retire the bridge.
func TestPruneDuringSwitchConversation(t *testing.T) {
	for _, scope := range []string{"", "/one"} {
		t.Run("scope="+scope, func(t *testing.T) {
			m := NewManager()
			defer m.Close()
			p := discovery.Pane{Socket: t.TempDir() + "/absent", PaneID: "%42", CWD: "/one"}
			ref := refOf(p)
			s := retainedTUI(m, ref, p.CWD, time.Now())
			s.pane = p
			s.bridge = bridge.NewPane(p.Socket, p.PaneID)
			s.w.inputMu.Lock()
			switched := make(chan error, 1)
			go func() {
				_, err := m.SwitchConversation(context.Background(), p, ModeRPC, false)
				switched <- err
			}()
			deadline := time.Now().Add(3 * time.Second)
			for !s.isSwitching() {
				if time.Now().After(deadline) {
					s.w.inputMu.Unlock()
					t.Fatal("switch never entered the handoff")
				}
				time.Sleep(time.Millisecond)
			}
			during := time.Now()
			m.Prune(scope, during, nil)
			live := m.Available(ref)
			active := m.HandoffRefs(scope, during)
			s.w.inputMu.Unlock()
			if err := <-switched; err == nil || s.isSwitching() {
				t.Fatalf("absent socket should fail and release the switch: %v", err)
			}
			if !live || s.ctx.Err() != nil {
				t.Fatal("inventory canceled the in-flight mode switch")
			}
			late := m.HandoffRefs(scope, during)
			if len(active) != 1 || active[0] != ref || len(late) != 1 || late[0] != ref ||
				len(m.HandoffRefs("/other", during)) != 0 || len(m.HandoffRefs(scope, time.Now())) != 0 {
				t.Fatal("handoff scope or cutoff not respected")
			}
			m.Prune(scope, during, nil)
			if !m.Available(ref) {
				t.Fatal("a late handoff inventory canceled the bridge")
			}
			m.Prune(scope, time.Now(), nil)
			if m.Available(ref) || s.ctx.Err() == nil {
				t.Fatal("a fresh inventory did not reclaim the deleted pane")
			}
		})
	}
}

func TestDetectDoesNotRetireUninitializedSession(t *testing.T) {
	m := NewManager()
	defer m.Close()
	p := discovery.Pane{Socket: t.TempDir() + "/absent", PaneID: "%42", CWD: "/one"}
	ref := refOf(p)
	s := retainedTUI(m, ref, p.CWD, time.Now())
	// Between publication in sessionForView and assigning the initial process.
	s.ready = make(chan struct{})
	m.DetectMode(context.Background(), p)
	if !m.Available(ref) {
		t.Fatal("inventory retired a session before its initial process was assigned")
	}
}
