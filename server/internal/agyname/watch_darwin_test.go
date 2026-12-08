//go:build darwin

package agyname

import (
	"context"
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
	return binderFixtureSource(key, fixtureFiles(t, root, testUUID, title)), key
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
func scanFixtureWatcher(t *testing.T, root string, source *fakeProcSource) (*Service, *nativeWatcher) {
	t.Helper()
	s, w := startFixtureWatcher(t, root, source, new(atomic.Int64))
	s.activity.read = func(_ context.Context, _ string, _ []string) (map[string]string, error) {
		return map[string]string{testUUID: "working"}, nil
	}
	// Run the real request handler inline so the test can inspect watch
	// registrations and deliver log events without racing the event loop.
	wake := s.wake
	s.wake = w.requests
	t.Cleanup(func() {
		s.wake = wake
		go w.run()
		s.Close()
	})
	return s, w
}

func TestNegativeForegroundRecoversOnNextScan(t *testing.T) {
	for _, name := range []string{"duplicate-comm", "not-foreground"} {
		t.Run(name, func(t *testing.T) {
			root := fixtureRoot(t)
			source, key := fixtureSource(t, root, "name")
			clean := append([]process(nil), source.table...)
			if name == "duplicate-comm" {
				duplicate := source.table[1]
				duplicate.key.pid++
				duplicate.parent = key.pid
				source.table = append(source.table, duplicate)
			} else {
				source.table[1].foreground = 10
			}
			s, _ := scanFixtureWatcher(t, root, source)
			pane, obs := fixturePane()
			ref, panes := paneRef(pane), []discovery.Pane{pane}
			ctx := context.Background()
			for range 2 {
				titles, activity := s.Project(ctx, panes, obs)
				if _, bound := s.view.Load().bound[ref]; bound || titles[ref] != "" || activity[ref] != "unknown" {
					t.Fatalf("bad foreground: bound=%v title=%q activity=%q", bound, titles[ref], activity[ref])
				}
			}
			source.table = clean
			titles, activity := s.Project(ctx, panes, obs)
			got, want := s.view.Load().bound[ref], activityBinding{key, root, testUUID}
			if got != want || titles[ref] != "name" || activity[ref] != "working" {
				t.Fatalf("first clean scan: binding=%+v want %+v, title=%q activity=%q", got, want, titles[ref], activity[ref])
			}
		})
	}
}

func TestZeroRootBindingRebindsAndArmsWatches(t *testing.T) {
	root := fixtureRoot(t)
	source, key := fixtureSource(t, root, "name")
	paths := source.paths[key]
	source.paths[key] = nil
	s, w := scanFixtureWatcher(t, root, source)
	pane, obs := fixturePane()
	ref, panes := paneRef(pane), []discovery.Pane{pane}
	ctx := context.Background()
	_, activity := s.Project(ctx, panes, obs)
	if got := s.view.Load().bound[ref]; got != (activityBinding{proc: key}) || activity[ref] != "idle" {
		t.Fatalf("zero-root binding = %+v, activity=%q; want bound and idle", got, activity[ref])
	}
	if len(w.watches) != 1 || w.watches[procWatchName(key)] == nil {
		t.Fatalf("zero-root watches = %v, want only the proc watch", w.watches)
	}

	source.paths[key] = paths
	titles, activity := s.Project(ctx, panes, obs)
	got, want := s.view.Load().bound[ref], activityBinding{key, root, testUUID}
	if got != want || titles[ref] != "name" || activity[ref] != "working" {
		t.Fatalf("rooted scan: binding=%+v want %+v, title=%q activity=%q", got, want, titles[ref], activity[ref])
	}
	log, title := w.watches[logWatchName(key)], w.watches[filepath.Join(root, "annotations", testUUID+".pbtxt")]
	if log == nil || log.path != paths[1] || title == nil || title.kind != "title" {
		t.Fatalf("rooted scan left log/title unwatched: log=%+v title=%+v", log, title)
	}
}

func TestRefreshToUnresolvedRechecksOnNextScan(t *testing.T) {
	root := fixtureRoot(t)
	source, key := fixtureSource(t, root, "name")
	clean := source.paths[key]
	// Make the second lock before arming watches. Only the log event below
	// changes which files are reported as held by the process.
	otherLock := fixtureFiles(t, root, secondUUID, "other")[0]
	s, w := scanFixtureWatcher(t, root, source)
	pane, obs := fixturePane()
	ref, panes := paneRef(pane), []discovery.Pane{pane}
	want := activityBinding{key, root, testUUID}
	s.Reconcile(panes, obs)
	if got := s.view.Load().bound[ref]; got != want {
		t.Fatalf("initial binding = %+v, want %+v", got, want)
	}
	reg := w.watches[logWatchName(key)]
	if reg == nil {
		t.Fatal("missing own-log watch")
	}
	source.paths[key] = append(clean, otherLock)
	now := time.Now()
	w.processBatch([]unix.Kevent_t{{Ident: reg.event.ident, Filter: reg.event.filter, Fflags: unix.NOTE_WRITE, Udata: (*byte)(unsafe.Pointer(reg.generation))}}, now)
	w.refreshDue(now.Add(mergeWindow))
	if _, bound := s.view.Load().bound[ref]; bound {
		t.Fatal("ambiguous log refresh kept the ref bound")
	}
	if walks, reads := source.counts(); walks != 1 || reads != 2 {
		t.Fatalf("log refresh IO=%d/%d, want 1/2", walks, reads)
	}

	source.paths[key] = clean
	if title := s.Reconcile(panes, obs)[ref]; title != "name" || s.view.Load().bound[ref] != want {
		t.Fatalf("first clean scan did not rebind: title=%q bound=%+v", title, s.view.Load().bound[ref])
	}
	if walks, reads := source.counts(); walks != 2 || reads != 3 {
		t.Fatalf("post-refresh rebind IO=%d/%d, want 2/3", walks, reads)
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
