package agyname

import (
	"log/slog"
	"maps"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/agentmirror/agentmirror/internal/discovery"
	"github.com/agentmirror/agentmirror/internal/nodeprobe"
)

type procKey struct {
	pid       int
	sec, usec int64
}
type process struct {
	key                       procKey
	parent, group, foreground int
	tty                       int32
	comm                      string
}
type procSource interface {
	processes() ([]process, error)
	files(procKey) ([]string, error)
}
type signature struct {
	pid               int
	command, provider string
}
type refBinding struct {
	signature signature
	key       procKey
	retry     bool // genuine I/O errors retry on the next existing scan, not a new timer
}
type binding struct {
	root, uuid, log, title string
	ambiguous, untrusted   bool
}
type projection struct {
	refs   map[string]refBinding
	titles map[string]string
	bound  map[string]activityBinding
	roots  map[string]*activityRoot
}
type reconcileRequest struct {
	panes        []discovery.Pane
	observations map[string]nodeprobe.Observation
	done         chan *projection
}

// Service publishes immutable projections; the native actor alone owns its
// mutable binder and descriptors. No state mutex spans process/file I/O.
type Service struct {
	view     atomic.Pointer[projection]
	requests chan reconcileRequest
	done     chan struct{}
	stop     atomic.Bool
	wakeMu   sync.Mutex // protects only wake/descriptor teardown, not binding state
	wake     func()
	activity activityCache
}

func New(log *slog.Logger, onChange func()) *Service {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return newPlatformService(log, onChange)
}

func paneRef(p discovery.Pane) string { return p.Socket + "\x1f" + p.PaneID }
func paneSignature(p discovery.Pane, obs nodeprobe.Observation) signature {
	return signature{p.PanePID, p.Command, obs.Provider}
}

// Reconcile returns only titles. Unchanged resolved signatures are immutable-map
// lookups; unresolved refs are re-checked on each existing scan. Scoped scans
// never invalidate unrelated workspaces.
func (s *Service) Reconcile(panes []discovery.Pane, observations map[string]nodeprobe.Observation) map[string]string {
	return s.reconcile(panes, observations).paneTitles(panes)
}

func (v *projection) paneTitles(panes []discovery.Pane) map[string]string {
	if v == nil {
		return nil
	}
	out := make(map[string]string)
	for _, p := range panes {
		ref := paneRef(p)
		if title := v.titles[ref]; title != "" {
			out[ref] = title
		}
	}
	return out
}

func (s *Service) reconcile(panes []discovery.Pane, observations map[string]nodeprobe.Observation) *projection {
	if s == nil || s.requests == nil || s.stop.Load() {
		return nil
	}
	view := s.view.Load()
	changed := false
	for _, p := range panes {
		ref := paneRef(p)
		obs := observations[ref]
		old, exists := view.refs[ref]
		b, bound := view.bound[ref]
		if (obs.Provider == "antigravity" && (!bound || b.root == "" || old.signature != paneSignature(p, obs))) ||
			(exists && obs.Provider != "antigravity") {
			changed = true
			break
		}
	}
	if !changed {
		return view
	}
	request := reconcileRequest{panes, observations, make(chan *projection, 1)}
	select {
	case s.requests <- request:
		s.signal()
	case <-s.done:
		return nil
	}
	select {
	case view := <-request.done:
		return view
	case <-s.done:
		return nil
	}
}

func (s *Service) signal() {
	s.wakeMu.Lock()
	defer s.wakeMu.Unlock()
	if s.wake != nil {
		s.wake()
	}
}
func (s *Service) Close() {
	if s == nil || s.done == nil {
		return
	}
	if s.stop.CompareAndSwap(false, true) {
		s.signal()
	}
	<-s.done
}

type binder struct {
	source         procSource
	refs           map[string]refBinding
	procs          map[procKey]*binding
	activityRoots  map[string]*activityRoot
	rootGeneration uint64
}

func newBinder(source procSource) *binder {
	return &binder{source: source, refs: make(map[string]refBinding), procs: make(map[procKey]*binding)}
}

// foregroundAgent is a fail-closed subset of nodeprobe's proctree policy:
// unlike provider detection's shell-held '+' fallback, a native title requires
// exactly one actual foreground Antigravity in this pane's tty.
func foregroundAgent(table []process, root int) (procKey, bool) {
	byPID := make(map[int]process, len(table))
	children := make(map[int][]int)
	for _, p := range table {
		byPID[p.key.pid] = p
		children[p.parent] = append(children[p.parent], p.key.pid)
	}
	pane, ok := byPID[root]
	if !ok || pane.tty == -1 {
		return procKey{}, false
	}
	stack := []int{root}
	seen := make(map[int]bool)
	var found []procKey
	for len(stack) > 0 {
		pid := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if seen[pid] {
			continue
		}
		seen[pid] = true
		if len(seen) > 4096 {
			return procKey{}, false
		}
		p := byPID[pid]
		if p.tty == pane.tty && p.group > 0 && p.group == p.foreground && filepath.Base(p.comm) == "antigravity" {
			found = append(found, p.key)
		}
		stack = append(stack, children[pid]...)
	}
	if len(found) != 1 {
		return procKey{}, false
	}
	return found[0], true
}

var uuidLock = regexp.MustCompile(`^([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12})\.lock$`)
var ownLog = regexp.MustCompile(`^cli-[^/]+\.log$`)

func ownedPath(path string, directory bool) bool {
	file, err := openOwned(path, directory, false)
	if err != nil {
		return false
	}
	file.Close()
	return true
}

// Paths originate only in the process's held vnode FDs. Old presence files on
// disk and cli.log symlinks are never used to infer the active conversation.
func bindingFromFiles(paths []string) binding {
	roots, locks, logs := make(map[string]bool), make(map[string]string), make(map[string]bool)
	var out binding
	owned := func(path, root string, directory bool) bool {
		if !ownedPath(path, directory) || !ownedPath(root, true) {
			out.untrusted = true
			return false
		}
		return true
	}
	for _, path := range paths {
		if !filepath.IsAbs(path) || filepath.Clean(path) != path {
			continue
		}
		dir, base := filepath.Dir(path), filepath.Base(path)
		root := filepath.Dir(dir)
		switch {
		case filepath.Base(dir) == "presence" && uuidLock.MatchString(base) && filepath.Base(root) == "antigravity-cli" && owned(path, root, false):
			roots[root] = true
			locks[path] = strings.TrimSuffix(base, ".lock")
		case filepath.Base(dir) == "log" && ownLog.MatchString(base) && filepath.Base(root) == "antigravity-cli" && owned(path, root, false):
			roots[root] = true
			logs[path] = true
		case (base == "presence" || base == "annotations" || base == "log") && filepath.Base(dir) == "antigravity-cli" && owned(path, dir, true):
			roots[dir] = true
		}
	}
	out.ambiguous = len(roots) > 1 || len(locks) > 1
	if len(roots) != 1 {
		return out
	}
	for root := range roots {
		out.root = root
	}
	if len(locks) == 1 {
		for path, uuid := range locks {
			if filepath.Dir(filepath.Dir(path)) == out.root {
				out.uuid = uuid
			}
		}
	}
	if len(logs) == 1 {
		for path := range logs {
			out.log = path
		}
	}
	return out
}

func (b *binder) reconcile(panes []discovery.Pane, observations map[string]nodeprobe.Observation) []procKey {
	var table []process
	var tableErr error
	readTable := false
	fresh := make(map[procKey]bool)
	for _, p := range panes {
		ref, sig := paneRef(p), paneSignature(p, observations[paneRef(p)])
		if sig.provider != "antigravity" {
			delete(b.refs, ref)
			continue
		}
		old, had := b.refs[ref]
		settled := had && !old.retry && b.resolved(old.key)
		if settled && old.signature == sig {
			continue
		}
		if !readTable {
			table, tableErr = b.source.processes()
			readTable = true
		}
		if tableErr != nil {
			if had && b.procs[old.key] != nil {
				old.retry = true
				b.refs[ref] = old
			} else {
				delete(b.refs, ref)
			}
			continue
		}
		key, ok := foregroundAgent(table, p.PanePID)
		b.refs[ref] = refBinding{signature: sig, key: key}
		if !ok {
			continue
		}
		if _, exists := b.procs[key]; !exists || (!settled && !fresh[key]) {
			paths, err := b.source.files(key)
			if err != nil {
				if exists {
					value := b.refs[ref]
					value.retry = true
					b.refs[ref] = value
				} else {
					delete(b.refs, ref)
				}
				continue
			}
			value := bindingFromFiles(paths)
			b.procs[key] = &value
			fresh[key] = true
		}
	}
	used := make(map[procKey]bool)
	for _, ref := range b.refs {
		used[ref.key] = true
	}
	for key := range b.procs {
		if !used[key] {
			delete(b.procs, key)
		}
	}
	keys := make([]procKey, 0, len(fresh))
	for key := range fresh {
		keys = append(keys, key)
	}
	return keys
}

func (b *binder) resolved(key procKey) bool {
	p := b.procs[key]
	return p != nil && !p.ambiguous && !p.untrusted && p.root != ""
}

func (b *binder) retry(key procKey) {
	for ref, value := range b.refs {
		if value.key == key {
			value.retry = true
			b.refs[ref] = value
		}
	}
}

func (b *binder) exit(key procKey) {
	delete(b.procs, key)
	for ref, value := range b.refs {
		// Evict signatures as well: a restart between scans may leave all four
		// signature fields identical under the same shell.
		if value.key == key {
			delete(b.refs, ref)
		}
	}
}
func (b *binder) snapshot() *projection {
	out := &projection{refs: maps.Clone(b.refs), titles: make(map[string]string), bound: make(map[string]activityBinding)}
	sets := make(map[string]map[procKey]string)
	for ref, value := range b.refs {
		proc := b.procs[value.key]
		if proc == nil {
			continue
		}
		if proc.title != "" {
			out.titles[ref] = proc.title
		}
		if value.retry || proc.ambiguous || proc.untrusted {
			continue
		}
		out.bound[ref] = activityBinding{value.key, proc.root, proc.uuid}
		if proc.uuid != "" {
			if sets[proc.root] == nil {
				sets[proc.root] = make(map[procKey]string)
			}
			sets[proc.root][value.key] = proc.uuid
		}
	}
	out.roots = make(map[string]*activityRoot, len(sets))
	for root, set := range sets {
		previous := b.activityRoots[root]
		if previous != nil && maps.Equal(previous.bound, set) {
			out.roots[root] = previous
			continue
		}
		b.rootGeneration++
		out.roots[root] = &activityRoot{b.rootGeneration, set}
	}
	b.activityRoots = out.roots
	return out
}
