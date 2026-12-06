//go:build darwin

package agyname

import (
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/agentmirror/agentmirror/internal/discovery"
	"github.com/agentmirror/agentmirror/internal/nodeprobe"
)

func TestTransientRefreshRetainsListenersAndRetriesOnExistingScan(t *testing.T) {
	root := fixtureRoot(t)
	source, key := fixtureSource(t, root, "first")
	second := fixtureFiles(t, root, secondUUID, "second")
	var changes atomic.Int64
	s, w := startFixtureWatcher(t, root, source, &changes)
	pane, obs := fixturePane()
	fresh := w.b.reconcile([]discovery.Pane{pane}, obs)
	w.syncWatches()
	for _, key := range fresh {
		w.readBinding(key)
	}
	w.publish(false)
	before := *w.b.procs[key]
	source.fileErrors = map[procKey]int{key: 1}
	now := time.Now()
	w.pending[key] = pendingWork{due: now, flags: refreshFiles | refreshTitle}
	w.refreshDue(now)
	if got := *w.b.procs[key]; got != before {
		t.Fatalf("last-good binding destroyed: got=%+v before=%+v", got, before)
	}
	for _, name := range []string{procWatchName(key), logWatchName(key), filepath.Join(root, "presence"), filepath.Join(root, "annotations"), filepath.Join(root, "annotations", testUUID+".pbtxt")} {
		if w.watches[name] == nil {
			t.Fatalf("transient failure removed listener %s", name)
		}
	}
	// No subsequent filesystem event: recovery must use the existing scan.
	source.mu.Lock()
	source.paths[key] = second
	source.mu.Unlock()
	go w.run()
	t.Cleanup(s.Close)
	if got := s.Reconcile([]discovery.Pane{pane}, obs)[paneRef(pane)]; got != "second" {
		t.Fatalf("next scan did not recover: %q", got)
	}
}

func TestAlternatingRequestProvidersNeverNotifyOrWakeOnClose(t *testing.T) {
	root := fixtureRoot(t)
	source, _ := fixtureSource(t, root, "name")
	var changes atomic.Int64
	s, w := startFixtureWatcher(t, root, source, &changes)
	go w.run()
	pane, known := fixturePane()
	unknown := map[string]nodeprobe.Observation{paneRef(pane): {Provider: "unknown"}}
	for range 10 {
		if got := s.Reconcile([]discovery.Pane{pane}, known)[paneRef(pane)]; got != "name" {
			t.Fatal(got)
		}
		if got := s.Reconcile([]discovery.Pane{pane}, unknown)[paneRef(pane)]; got != "" {
			t.Fatal(got)
		}
	}
	s.Close()
	if changes.Load() != 0 {
		t.Fatalf("request/close feedback callbacks=%d", changes.Load())
	}
}
