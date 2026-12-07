package agyname

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"
	"testing"

	"github.com/agentmirror/agentmirror/internal/discovery"
	"github.com/agentmirror/agentmirror/internal/nodeprobe"
)

const testUUID = "12345678-1234-1234-1234-123456789abc"
const secondUUID = "abcdef12-1234-1234-1234-123456789abc"

type fakeProcSource struct {
	mu           sync.Mutex
	table        []process
	paths        map[procKey][]string
	walks, reads int
	walkErrors   int
	fileErrors   map[procKey]int
}

func (f *fakeProcSource) processes() ([]process, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.walks++
	if f.walkErrors > 0 {
		f.walkErrors--
		return nil, errors.New("transient process read")
	}
	return append([]process(nil), f.table...), nil
}
func (f *fakeProcSource) files(key procKey) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.reads++
	if f.fileErrors[key] > 0 {
		f.fileErrors[key]--
		return nil, errors.New("transient FD read")
	}
	paths, ok := f.paths[key]
	if !ok {
		return nil, errors.New("missing process")
	}
	return append([]string(nil), paths...), nil
}
func (f *fakeProcSource) counts() (int, int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.walks, f.reads
}
func fixtureRoot(t *testing.T) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("native filesystem helper is Unix-only")
	}
	tmp, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(tmp, "antigravity-cli")
	for _, dir := range []string{"presence", "annotations", "log"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0700); err != nil {
			t.Fatal(err)
		}
	}
	return root
}
func fixtureFiles(t *testing.T, root, uuid, title string) []string {
	t.Helper()
	paths := []string{filepath.Join(root, "presence", uuid+".lock"), filepath.Join(root, "log", "cli-fixture.log")}
	for _, path := range paths {
		if err := os.WriteFile(path, nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "annotations", uuid+".pbtxt"), []byte("title: "+strconv.Quote(title)), 0600); err != nil {
		t.Fatal(err)
	}
	return append(paths, filepath.Join(root, "presence"), filepath.Join(root, "annotations"))
}
func fixturePane() (discovery.Pane, map[string]nodeprobe.Observation) {
	p := discovery.Pane{Socket: "/fixture/socket", PaneID: "%0", PanePID: 10, Command: "antigravity"}
	return p, map[string]nodeprobe.Observation{paneRef(p): {Provider: "antigravity", Activity: "unknown"}}
}
func TestForegroundSelectionMatchesExecForkAndSharedWrapperGroup(t *testing.T) {
	for _, tc := range []struct {
		name     string
		root     process
		children []process
		want     bool
	}{
		{"exec", process{key: procKey{10, 1, 0}, group: 10, foreground: 10, tty: 7, comm: "antigravity"}, nil, true},
		{"fork", process{key: procKey{10, 1, 0}, group: 10, foreground: 11, tty: 7, comm: "zsh"}, []process{{key: procKey{11, 2, 0}, parent: 10, group: 11, foreground: 11, tty: 7, comm: "antigravity"}}, true},
		{"same foreground group", process{key: procKey{10, 1, 0}, group: 10, foreground: 10, tty: 7, comm: "sh"}, []process{{key: procKey{11, 2, 0}, parent: 10, group: 10, foreground: 10, tty: 7, comm: "antigravity"}}, true},
		{"background fallback forbidden", process{key: procKey{10, 1, 0}, group: 10, foreground: 10, tty: 7, comm: "sh"}, []process{{key: procKey{11, 2, 0}, parent: 10, group: 11, foreground: 10, tty: 7, comm: "antigravity"}}, false},
		{"different tty", process{key: procKey{10, 1, 0}, tty: 7, comm: "sh"}, []process{{key: procKey{11, 2, 0}, parent: 10, group: 11, foreground: 11, tty: 8, comm: "antigravity"}}, false},
		{"agy is not comm", process{key: procKey{10, 1, 0}, group: 10, foreground: 10, tty: 7, comm: "agy"}, nil, false},
		{"no tty", process{key: procKey{10, 1, 0}, group: 10, foreground: 10, tty: -1, comm: "antigravity"}, nil, false},
		{"ambiguous", process{key: procKey{10, 1, 0}, group: 10, foreground: 10, tty: 7, comm: "antigravity"}, []process{{key: procKey{11, 2, 0}, parent: 10, group: 10, foreground: 10, tty: 7, comm: "antigravity"}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, ok := foregroundAgent(append([]process{tc.root}, tc.children...), 10)
			if ok != tc.want {
				t.Fatalf("selected=%v want %v", ok, tc.want)
			}
		})
	}
}
func TestBindingUsesHeldUUIDNotPersistentFilesOrFDNumbers(t *testing.T) {
	root := fixtureRoot(t)
	first := fixtureFiles(t, root, testUUID, "first")
	second := fixtureFiles(t, root, secondUUID, "second")
	if got := bindingFromFiles(first); got.root != root || got.uuid != testUUID || got.log != first[1] {
		t.Fatalf("binding=%+v", got)
	}
	if got := bindingFromFiles(second); got.uuid != secondUUID {
		t.Fatalf("old persistent lock won: %+v", got)
	}
	if got := bindingFromFiles(append(first, second[0])); got.uuid != "" {
		t.Fatalf("ambiguous locks bound: %+v", got)
	}
	other := fixtureRoot(t)
	if got := bindingFromFiles(append(first, fixtureFiles(t, other, testUUID, "other")...)); got.root != "" || got.uuid != "" {
		t.Fatalf("multiple roots bound: %+v", got)
	}
	pending := bindingFromFiles(first[1:])
	if pending.root != root || pending.uuid != "" {
		t.Fatalf("pending root discovery=%+v", pending)
	}
	if err := os.Remove(first[0]); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(second[0], first[0]); err != nil {
		t.Fatal(err)
	}
	if got := bindingFromFiles(first); got.uuid != "" {
		t.Fatal("symlink presence accepted")
	}
}
func TestUnchangedAndNegativeSignaturesDoNoProcessIO(t *testing.T) {
	root := fixtureRoot(t)
	key := procKey{11, 2, 3}
	source := &fakeProcSource{table: []process{{key: procKey{10, 1, 0}, tty: 7}, {key: key, parent: 10, group: 11, foreground: 11, tty: 7, comm: "antigravity"}}, paths: map[procKey][]string{key: fixtureFiles(t, root, testUUID, "name")}}
	b := newBinder(source)
	pane, obs := fixturePane()
	b.reconcile([]discovery.Pane{pane}, obs)
	for range 10 {
		b.reconcile([]discovery.Pane{pane}, obs)
	}
	if walks, reads := source.counts(); walks != 1 || reads != 1 {
		t.Fatalf("unchanged IO=%d/%d", walks, reads)
	}
	pane.PanePID = 999
	b.reconcile([]discovery.Pane{pane}, obs)
	for range 10 {
		b.reconcile([]discovery.Pane{pane}, obs)
	}
	if walks, reads := source.counts(); walks != 2 || reads != 1 {
		t.Fatalf("negative cached IO=%d/%d", walks, reads)
	}
	obs[paneRef(pane)] = nodeprobe.Observation{Provider: "pi"}
	b.reconcile([]discovery.Pane{pane}, obs)
	if len(b.refs) != 0 || len(b.procs) != 0 {
		t.Fatal("changed provider retained native authority")
	}
}
func TestExitEvictsSignatureForRestartWithinOneScanInterval(t *testing.T) {
	root := fixtureRoot(t)
	old, next := procKey{11, 2, 3}, procKey{11, 4, 5} // PID reuse, different birth
	pane, obs := fixturePane()
	source := &fakeProcSource{table: []process{{key: procKey{10, 1, 0}, tty: 7}, {key: old, parent: 10, group: 11, foreground: 11, tty: 7, comm: "antigravity"}}, paths: map[procKey][]string{old: fixtureFiles(t, root, testUUID, "old")}}
	b := newBinder(source)
	b.reconcile([]discovery.Pane{pane}, obs)
	b.procs[old].title = "old"
	b.exit(old)
	if len(b.refs) != 0 || len(b.snapshot().titles) != 0 {
		t.Fatal("NOTE_EXIT kept signature/override")
	}
	source.table[1].key = next
	source.paths[next] = fixtureFiles(t, root, secondUUID, "new")
	b.reconcile([]discovery.Pane{pane}, obs) // exact same pane signature: no intermediate shell scan
	if b.refs[paneRef(pane)].key != next || b.procs[next].uuid != secondUUID {
		t.Fatal("same-signature restart not rebound")
	}
}
