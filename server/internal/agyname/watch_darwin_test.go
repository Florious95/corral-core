//go:build darwin

package agyname

import (
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"unsafe"

	"github.com/agentmirror/agentmirror/internal/discovery"
	"golang.org/x/sys/unix"
)

func replaceTitle(t *testing.T, path, title string) {
	t.Helper()
	tmp := path + ".replace.tmp"
	if err := os.WriteFile(tmp, []byte("title: "+strconv.Quote(title)), 0600); err != nil {
		t.Error(err)
		return
	}
	if err := os.Rename(tmp, path); err != nil {
		t.Error(err)
	}
}
func startFixtureWatcher(t *testing.T, root string, source *fakeProcSource, changes *atomic.Int64) (*Service, *nativeWatcher) {
	t.Helper()
	s, w, err := newNativeWatcher(slog.New(slog.DiscardHandler), func() { changes.Add(1) }, source)
	if err != nil {
		t.Fatal(err)
	}
	return s, w
}
func fixtureSource(t *testing.T, root, title string) (*fakeProcSource, procKey) {
	t.Helper()
	key := procKey{os.Getpid(), 1, 2}
	return &fakeProcSource{table: []process{{key: procKey{10, 1, 0}, tty: 7}, {key: key, parent: 10, group: 11, foreground: 11, tty: 7, comm: "antigravity"}}, paths: map[procKey][]string{key: fixtureFiles(t, root, testUUID, title)}}, key
}
func awaitTitle(t *testing.T, s *Service, ref, want string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if s.view.Load().titles[ref] == want {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("title=%q want=%q", s.view.Load().titles[ref], want)
}
func TestArmBeforeReadSurvivesAtomicReplaceInEveryGap(t *testing.T) {
	for _, gap := range []string{"before-open", "before-read", "before-recheck"} {
		t.Run(gap, func(t *testing.T) {
			root := fixtureRoot(t)
			source, _ := fixtureSource(t, root, "old")
			var changes atomic.Int64
			s, w := startFixtureWatcher(t, root, source, &changes)
			var replaced atomic.Bool
			w.hook = func(stage, path string) {
				if stage == gap && replaced.CompareAndSwap(false, true) {
					replaceTitle(t, path, "replacement")
				}
			}
			// Initial handshake runs synchronously, before the actor starts.
			pane, obs := fixturePane()
			fresh := w.b.reconcile([]discovery.Pane{pane}, obs)
			w.syncWatches()
			for _, key := range fresh {
				w.readBinding(key)
			}
			w.publish(false)
			path := filepath.Join(root, "annotations", testUUID+".pbtxt")
			current, err := os.Lstat(path)
			if err != nil {
				t.Fatal(err)
			}
			reg := w.watches[path]
			if !replaced.Load() || reg == nil || !os.SameFile(reg.info, current) || s.view.Load().titles[paneRef(pane)] != "replacement" {
				t.Fatal("handshake left a surviving replacement unread/unwatched")
			}
			go w.run()
			t.Cleanup(s.Close)
			// No Reconcile/poll refresh: a later replace must reach the actor.
			replaceTitle(t, path, "later")
			awaitTitle(t, s, paneRef(pane), "later")
		})
	}
}
func TestRegisterRaceKeepsSurvivingFileWatchedWithoutAnotherDirectoryWrite(t *testing.T) {
	for _, race := range []error{unix.ENOENT, unix.ESTALE} {
		t.Run(race.Error(), func(t *testing.T) {
			root := fixtureRoot(t)
			source, _ := fixtureSource(t, root, "before")
			var changes atomic.Int64
			s, w := startFixtureWatcher(t, root, source, &changes)
			var injected atomic.Bool
			path := filepath.Join(root, "annotations", testUUID+".pbtxt")
			w.registrationFault = func(candidate string) error {
				if candidate == path && injected.CompareAndSwap(false, true) {
					// The directory event is queued while its parent is armed. No
					// directory write follows the simulated failed registration.
					replaceTitle(t, path, "survivor")
					return race
				}
				return nil
			}
			pane, obs := fixturePane()
			fresh := w.b.reconcile([]discovery.Pane{pane}, obs)
			w.syncWatches()
			for _, key := range fresh {
				w.readBinding(key)
			}
			w.publish(false)
			go w.run()
			t.Cleanup(s.Close)
			awaitTitle(t, s, paneRef(pane), "survivor")
			if !injected.Load() {
				t.Fatal("registration race was not exercised")
			}
			// In-place WRITE exercises the survivor's per-file watch, without
			// relying on another annotations directory replacement event.
			if err := os.WriteFile(path, []byte(`title: "in-place"`), 0600); err != nil {
				t.Fatal(err)
			}
			awaitTitle(t, s, paneRef(pane), "in-place")
		})
	}
}
func TestNoFeedbackAndExitThenSameSignatureRebind(t *testing.T) {
	root := fixtureRoot(t)
	source, key := fixtureSource(t, root, "first")
	var changes atomic.Int64
	s, w := startFixtureWatcher(t, root, source, &changes)
	pane, obs := fixturePane()
	fresh := w.b.reconcile([]discovery.Pane{pane}, obs)
	w.syncWatches()
	for _, key := range fresh {
		w.readBinding(key)
	}
	w.publish(false)
	if changes.Load() != 0 {
		t.Fatal("request-origin initial binding notified")
	}
	walks, reads := source.counts()
	for range 10 {
		if got := s.Reconcile([]discovery.Pane{pane}, obs)[paneRef(pane)]; got != "first" {
			t.Fatal(got)
		}
	}
	if a, b := source.counts(); a != walks || b != reads || changes.Load() != 0 {
		t.Fatal("unchanged Reconcile performed IO/callback")
	}
	reg := w.watches[procWatchName(key)]
	w.processBatch([]unix.Kevent_t{{Ident: reg.event.ident, Filter: unix.EVFILT_PROC, Fflags: unix.NOTE_EXIT, Udata: (*byte)(unsafe.Pointer(reg.generation))}}, time.Now())
	if changes.Load() != 1 || len(s.view.Load().refs) != 0 {
		t.Fatal("exit did not evict signature and publish removal once")
	}
	// Reused PID/new birth, same shell/pane/command/provider; no shell scan.
	next := procKey{key.pid, 3, 4}
	source.mu.Lock()
	source.table[1].key = next
	source.paths[next] = fixtureFiles(t, root, secondUUID, "second")
	source.mu.Unlock()
	go w.run()
	t.Cleanup(s.Close)
	if got := s.Reconcile([]discovery.Pane{pane}, obs)[paneRef(pane)]; got != "second" {
		t.Fatalf("rebind title=%q", got)
	}
	if changes.Load() != 1 {
		t.Fatalf("event exit callbacks=%d want 1; request rebind must not notify", changes.Load())
	}
	for range 10 {
		s.Reconcile([]discovery.Pane{pane}, obs)
	}
	if changes.Load() != 1 {
		t.Fatal("unchanged rebind made cadence feedback")
	}
}
func TestKqueueGenerationRejectsReusedDescriptorEvents(t *testing.T) {
	root := fixtureRoot(t)
	source, key := fixtureSource(t, root, "name")
	var changes atomic.Int64
	s, w := startFixtureWatcher(t, root, source, &changes)
	path := filepath.Join(root, "log", "cli-fixture.log")
	old, err := w.add(logWatchName(key), path, "log", key)
	if err != nil {
		t.Fatal(err)
	}
	stale := unix.Kevent_t{Ident: old.event.ident, Filter: old.event.filter, Fflags: unix.NOTE_WRITE, Udata: (*byte)(unsafe.Pointer(old.generation))}
	w.remove(old)
	current, err := w.add(logWatchName(key), path, "log", key)
	if err != nil {
		t.Fatal(err)
	}
	w.b.procs[key] = &binding{root: root, log: path}
	w.processBatch([]unix.Kevent_t{stale}, time.Now())
	if len(w.pending) != 0 || *old.generation == *current.generation {
		t.Fatal("stale generation accepted")
	}
	go w.run()
	s.Close()
}
func TestFixedPerPIDGateDoesNotPostponeContinuousWrites(t *testing.T) {
	root := fixtureRoot(t)
	source, key := fixtureSource(t, root, "first")
	var changes atomic.Int64
	s, w := startFixtureWatcher(t, root, source, &changes)
	w.b.procs[key] = &binding{}
	start := time.Now()
	w.enqueue(key, refreshFiles, start)
	for i := 1; i < 50; i++ {
		w.enqueue(key, refreshTitle, start.Add(time.Duration(i)*time.Millisecond))
	}
	p := w.pending[key]
	if !p.due.Equal(start.Add(50*time.Millisecond)) || p.flags != refreshFiles|refreshTitle {
		t.Fatal("trailing debounce postponed the fixed window")
	}
	other := procKey{key.pid + 1, 1, 0}
	w.b.procs[other] = &binding{}
	w.enqueue(other, refreshFiles, start.Add(25*time.Millisecond))
	if !w.pending[other].due.Equal(start.Add(75 * time.Millisecond)) {
		t.Fatal("gate is not per PID")
	}
	go w.run()
	s.Close()
}
func TestOwnLogRebindsResumeWhileContinuousWritesAndIgnoresTmp(t *testing.T) {
	root := fixtureRoot(t)
	source, key := fixtureSource(t, root, "first")
	var changes atomic.Int64
	s, w := startFixtureWatcher(t, root, source, &changes)
	go w.run()
	t.Cleanup(s.Close)
	pane, obs := fixturePane()
	if got := s.Reconcile([]discovery.Pane{pane}, obs)[paneRef(pane)]; got != "first" {
		t.Fatal(got)
	}
	// Pre-existing second conversation: resume changes only held FD paths and
	// the already-existing own log. There is no new presence/annotation event.
	second := fixtureFiles(t, root, secondUUID, "resumed")
	time.Sleep(80 * time.Millisecond)
	baselineChanges := changes.Load()
	source.mu.Lock()
	source.paths[key] = second
	source.mu.Unlock()
	log, err := os.OpenFile(second[1], os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()
	until := time.Now().Add(180 * time.Millisecond)
	for time.Now().Before(until) {
		if _, err := log.WriteString("metadata-only fixture event\n"); err != nil {
			t.Fatal(err)
		}
		time.Sleep(time.Millisecond)
	}
	awaitTitle(t, s, paneRef(pane), "resumed")
	if changes.Load() != baselineChanges+1 {
		t.Fatalf("same resume changed projection %d times", changes.Load()-baselineChanges)
	}
	if _, reads := source.counts(); reads > 6 {
		t.Fatalf("per-PID gate over-scanned: %d", reads)
	}
	if err := os.WriteFile(filepath.Join(root, "annotations", secondUUID+".pbtxt.random.tmp"), []byte(`title:"must not appear"`), 0600); err != nil {
		t.Fatal(err)
	}
	time.Sleep(80 * time.Millisecond)
	if got := s.view.Load().titles[paneRef(pane)]; got != "resumed" {
		t.Fatalf("tmp replaced title: %q", got)
	}
}
func TestNativeLibprocReadsOnlySelfFixturePathsAndRejectsPIDReuse(t *testing.T) {
	root := fixtureRoot(t)
	paths := fixtureFiles(t, root, testUUID, "name")
	if err := os.WriteFile(paths[1], []byte(strings.Repeat("log-body-never-read", 1000)), 0600); err != nil {
		t.Fatal(err)
	}
	var held []*os.File
	for _, path := range paths {
		file, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		held = append(held, file)
		defer file.Close()
	}
	source := nativeProcSource{}
	table, err := source.processes()
	if err != nil {
		t.Fatal(err)
	}
	var key procKey
	for _, p := range table {
		if p.key.pid == os.Getpid() {
			key = p.key
		}
	}
	if key.pid == 0 {
		t.Fatal("self absent from kern.proc.all")
	}
	got, err := source.files(key)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range paths {
		found := false
		for _, path := range got {
			if path == want {
				found = true
			}
		}
		if !found {
			t.Fatalf("own fixture fd missing: %s", want)
		}
	}
	key.sec++
	if _, err := source.files(key); err == nil {
		t.Fatal("PID reuse/start-time mismatch accepted")
	}
	if !ownedPath(paths[1], false) {
		t.Fatal("large own log was incorrectly treated as a <=4KiB annotation")
	}
}
