package agyname

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/agentmirror/agentmirror/internal/discovery"
	"github.com/agentmirror/agentmirror/internal/nodeprobe"
)

func TestActivityBindingConflicts(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("native filesystem helper is Unix-only")
	}
	lock := func(dir, uuid string) string {
		t.Helper()
		parent := filepath.Join(dir, "antigravity-cli", "presence")
		if err := os.MkdirAll(parent, 0o700); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(parent, uuid+".lock")
		if err := os.WriteFile(path, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	a := "11111111-1111-4111-8111-111111111111"
	b := "22222222-2222-4222-8222-222222222222"
	root := t.TempDir()
	one, two, other := lock(root, a), lock(root, b), lock(t.TempDir(), b)
	link := filepath.Join(filepath.Dir(one), "33333333-3333-4333-8333-333333333333.lock")
	if err := os.Symlink(one, link); err != nil {
		t.Fatal(err)
	}
	if got := bindingFromFiles([]string{link}); !got.untrusted {
		t.Fatalf("untrusted FD path looked like a pristine binding: %+v", got)
	}
	for _, tc := range []struct {
		name      string
		files     []string
		ambiguous bool
		uuid      string
	}{
		{"zero", nil, false, ""},
		{"pending", []string{filepath.Dir(one)}, false, ""},
		{"unique duplicate FD", []string{one, one}, false, a},
		{"two locks", []string{one, two}, true, ""},
		{"two roots", []string{one, other}, true, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := bindingFromFiles(tc.files)
			if got.ambiguous != tc.ambiguous || got.uuid != tc.uuid {
				t.Fatalf("binding = %+v", got)
			}
		})
	}
}

func TestActivityBatchSharesAcross100Workspaces(t *testing.T) {
	b := newBinder(nil)
	panes := make([]discovery.Pane, 100)
	observations := make(map[string]nodeprobe.Observation)
	for i := range panes {
		p := discovery.Pane{Socket: "/owned", PaneID: fmt.Sprintf("%%%d", i), CWD: fmt.Sprintf("/ws/%d", i)}
		panes[i] = p
		ref, key := paneRef(p), (procKey{i + 1, 1, 0})
		observations[ref] = nodeprobe.Observation{Provider: "antigravity", Activity: "unknown"}
		b.refs[ref] = refBinding{key: key}
		b.procs[key] = &binding{root: "root", uuid: fmt.Sprint(i)}
	}
	var reads atomic.Int32
	started, release := make(chan struct{}), make(chan struct{})
	service := &Service{activity: activityCache{read: func(_ context.Context, _ string, ids []string) (map[string]string, error) {
		if reads.Add(1) == 1 {
			close(started)
		}
		<-release
		if len(ids) != 100 {
			return nil, fmt.Errorf("query has %d IDs instead of 100", len(ids))
		}
		return map[string]string{"0": "working"}, nil
	}}}
	view := b.snapshot()
	service.view.Store(view)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	var workers sync.WaitGroup
	gate := make(chan struct{})
	for i, pane := range panes {
		workers.Go(func() {
			<-gate
			got := service.projectActivity(ctx, view, []discovery.Pane{pane}, observations)[paneRef(pane)]
			want := "idle" // valid missing row, not an I/O failure
			if i == 0 {
				want = "working"
			}
			if got != want {
				t.Errorf("pane %d activity = %q, want %q", i, got, want)
			}
		})
	}
	close(gate)
	select {
	case <-started:
	case <-ctx.Done():
		t.Error("batch never started")
	}
	// A no-op refresh, including a title change, does not create an activity
	// generation even if it arrives with concurrent L1/L2 readers in flight.
	b.procs[procKey{1, 1, 0}].title = "new title"
	next := b.snapshot()
	if next.roots["root"] != view.roots["root"] || next.titles[paneRef(panes[0])] != "new title" {
		t.Error("title refresh churned the root generation or lost the title")
	}
	service.view.Store(next)
	close(release)
	workers.Wait()
	if got := reads.Load(); got != 1 {
		t.Fatalf("root reads = %d, want one", got)
	}
}

func TestActivityFencesResumeAndDistinguishesFaultFromPristine(t *testing.T) {
	b := newBinder(nil)
	pane := discovery.Pane{Socket: "/owned", PaneID: "%1"}
	ref, key := paneRef(pane), (procKey{1, 1, 0})
	panes := []discovery.Pane{pane}
	observations := map[string]nodeprobe.Observation{ref: {Provider: "antigravity"}}
	b.refs[ref] = refBinding{key: key}
	b.procs[key] = &binding{root: "root", uuid: "old"}
	old := b.snapshot()
	var reads int
	s := &Service{}
	s.activity.read = func(_ context.Context, _ string, ids []string) (map[string]string, error) {
		reads++
		if reads == 1 {
			b.procs[key].uuid = "new"
			sampleView := b.snapshot()
			if sampleView.roots["root"].generation <= old.roots["root"].generation {
				t.Errorf("resume failed to increment the root generation")
			}
			s.view.Store(sampleView)
			return map[string]string{"old": "working"}, nil
		}
		if len(ids) != 1 || ids[0] != "new" {
			t.Errorf("queried wrong resumed IDs: %v", ids)
		}
		return nil, errors.New("I/O fault")
	}
	s.view.Store(old)
	ctx := context.Background()
	if got := s.projectActivity(ctx, old, panes, observations)[ref]; got != "unknown" {
		t.Fatalf("in-flight stale UUID projected %q", got)
	}
	if got := s.projectActivity(ctx, s.view.Load(), panes, observations)[ref]; got != "unknown" || reads != 2 {
		t.Fatalf("query fault projected %q, reads=%d", got, reads)
	}
	b.procs[key].uuid = ""
	b.procs[key].root = ""
	view := b.snapshot()
	s.view.Store(view)
	if got := s.projectActivity(ctx, view, panes, observations)[ref]; got != "idle" || reads != 2 {
		t.Fatalf("pristine pane projected %q, reads=%d", got, reads)
	}
	b.procs[key].ambiguous = true
	view = b.snapshot()
	s.view.Store(view)
	if got := s.projectActivity(ctx, view, panes, observations)[ref]; got != "unknown" || reads != 2 {
		t.Fatalf("ambiguous pane projected %q, reads=%d", got, reads)
	}
	b.procs[key].ambiguous = false
	for _, fault := range []string{"untrusted", "retry"} {
		b.procs[key].untrusted = fault == "untrusted"
		b.refs[ref] = refBinding{key: key, retry: fault == "retry"}
		view := b.snapshot()
		s.view.Store(view)
		if got := s.projectActivity(ctx, view, panes, observations)[ref]; got != "unknown" || reads != 2 {
			t.Errorf("%s pane projected %q, reads=%d", fault, got, reads)
		}
	}
}

func TestExitedAgentNeverReportsWorkingFromStaleToolWaitRow(t *testing.T) {
	b := newBinder(nil)
	pane, obs := fixturePane()
	panes := []discovery.Pane{pane}
	ref, key := paneRef(pane), procKey{11, 2, 3}
	b.refs[ref] = refBinding{key: key}
	b.procs[key] = &binding{root: "root", uuid: testUUID}
	var reads int
	s := &Service{activity: activityCache{read: func(_ context.Context, _ string, _ []string) (map[string]string, error) {
		reads++
		// Stub the decoded value of a stale (IDLE,1,0) row. Test
		// eviction independently of the decoder.
		return map[string]string{testUUID: "working"}, nil
	}}}
	ctx := context.Background()
	live := b.snapshot()
	s.view.Store(live)
	if got := s.projectActivity(ctx, live, panes, obs)[ref]; got != "working" || reads != 1 {
		t.Fatalf("live agent = %q after %d reads, want working after one read", got, reads)
	}

	b.exit(key)
	exited := b.snapshot()
	s.view.Store(exited)
	for _, view := range []*projection{exited, live} {
		if got := s.projectActivity(ctx, view, panes, obs)[ref]; got != "unknown" || reads != 1 {
			t.Errorf("exited agent = %q after %d reads, want unknown without a new read", got, reads)
		}
	}
}

func TestCanceledActivityProducerDoesNotPoisonNextCaller(t *testing.T) {
	root := &activityRoot{generation: 1, bound: map[procKey]string{{pid: 1}: "uuid"}}
	var calls int
	first, cancel := context.WithCancel(context.Background())
	defer cancel()
	s := &Service{activity: activityCache{read: func(ctx context.Context, _ string, _ []string) (map[string]string, error) {
		calls++
		if calls == 1 {
			cancel()
			return nil, ctx.Err()
		}
		return map[string]string{"uuid": "working"}, nil
	}}}
	s.view.Store(&projection{roots: map[string]*activityRoot{"root": root}})
	if got := s.sampleActivity(first, "root", root); got == nil || got.valid {
		t.Fatalf("canceled sample = %+v", got)
	}
	if got := s.sampleActivity(context.Background(), "root", root); got == nil || !got.valid || got.values["uuid"] != "working" || calls != 2 {
		t.Fatalf("fresh caller inherited canceled sample %+v, calls=%d", got, calls)
	}
}
