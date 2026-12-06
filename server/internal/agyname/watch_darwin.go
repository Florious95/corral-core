//go:build darwin

package agyname

import (
	"errors"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"strconv"
	"time"
	"unsafe"

	"golang.org/x/sys/unix"
)

const mergeWindow = 50 * time.Millisecond
const (
	refreshFiles = 1 << iota
	refreshTitle
)

type pendingWork struct {
	due   time.Time
	flags int
}
type watchKey struct {
	filter int16
	ident  uint64
}
type registration struct {
	name, path, kind string
	key              procKey
	file             *os.File
	info             os.FileInfo
	event            watchKey
	generation       *uint64
}
type nativeWatcher struct {
	s                 *Service
	b                 *binder
	log               *slog.Logger
	onChange          func()
	kq                int
	generation        uint64
	watches           map[string]*registration
	events            map[watchKey]*registration
	retired           []*uint64 // keep replaced tokens alive through the next delivered batch
	pending           map[procKey]pendingWork
	hook              func(stage, path string) // deterministic arm/read race seam; nil in production
	registrationFault func(path string) error  // per-file register-race seam; nil in production
}

func newPlatformService(log *slog.Logger, onChange func()) *Service {
	return newNativeService(log, onChange, nativeProcSource{})
}
func newNativeService(log *slog.Logger, onChange func(), source procSource) *Service {
	s, watcher, err := newNativeWatcher(log, onChange, source)
	if err != nil {
		log.Warn("agyname: watcher unavailable", "err", err)
		return &Service{}
	}
	go watcher.run()
	return s
}
func newNativeWatcher(log *slog.Logger, onChange func(), source procSource) (*Service, *nativeWatcher, error) {
	kq, err := unix.Kqueue()
	if err != nil {
		return nil, nil, err
	}
	unix.CloseOnExec(kq)
	_, err = unix.Kevent(kq, []unix.Kevent_t{{Ident: 1, Filter: unix.EVFILT_USER, Flags: unix.EV_ADD | unix.EV_CLEAR}}, nil, nil)
	if err != nil {
		unix.Close(kq)
		return nil, nil, err
	}
	s := &Service{requests: make(chan reconcileRequest, 16), done: make(chan struct{})}
	s.view.Store(&projection{refs: make(map[string]refBinding), titles: make(map[string]string)})
	w := &nativeWatcher{s: s, b: newBinder(source), log: log, onChange: onChange, kq: kq,
		watches: make(map[string]*registration), events: make(map[watchKey]*registration), pending: make(map[procKey]pendingWork)}
	s.wake = func() {
		_, _ = unix.Kevent(kq, []unix.Kevent_t{{Ident: 1, Filter: unix.EVFILT_USER, Fflags: unix.NOTE_TRIGGER}}, nil, nil)
	}
	return s, w, nil
}

func procWatchName(key procKey) string { return "proc:" + strconv.Itoa(key.pid) }
func logWatchName(key procKey) string  { return "log:" + strconv.Itoa(key.pid) }

func (w *nativeWatcher) add(name, path, kind string, key procKey) (*registration, error) {
	if old := w.watches[name]; old != nil {
		if old.path == path && old.key == key {
			if kind == "proc" {
				return old, nil
			}
			current, err := os.Lstat(path)
			if err == nil && os.SameFile(old.info, current) {
				return old, nil
			}
		}
		w.remove(old)
	}
	reg := &registration{name: name, path: path, kind: kind, key: key}
	flags := uint32(unix.NOTE_WRITE | unix.NOTE_EXTEND | unix.NOTE_DELETE | unix.NOTE_RENAME)
	if kind == "directory" {
		flags |= unix.NOTE_ATTRIB
	}
	if kind == "proc" {
		reg.event = watchKey{unix.EVFILT_PROC, uint64(key.pid)}
		flags = unix.NOTE_EXIT
	} else {
		file, err := openOwned(path, kind == "directory", true)
		if err != nil {
			return nil, err
		}
		reg.file = file
		reg.info, err = file.Stat()
		if err != nil {
			file.Close()
			return nil, err
		}
		reg.event = watchKey{unix.EVFILT_VNODE, uint64(file.Fd())}
	}
	if reg.file != nil && w.registrationFault != nil {
		if err := w.registrationFault(path); err != nil {
			reg.file.Close()
			return nil, err
		}
	}
	w.generation++
	reg.generation = new(uint64)
	*reg.generation = w.generation
	event := unix.Kevent_t{Ident: reg.event.ident, Filter: reg.event.filter, Flags: unix.EV_ADD | unix.EV_CLEAR,
		Fflags: flags, Udata: (*byte)(unsafe.Pointer(reg.generation))}
	if _, err := unix.Kevent(w.kq, []unix.Kevent_t{event}, nil, nil); err != nil {
		if reg.file != nil {
			reg.file.Close()
		}
		return nil, err // ENOENT/ESTALE are per-file races, never loop failures.
	}
	w.watches[name], w.events[reg.event] = reg, reg
	return reg, nil
}
func (w *nativeWatcher) remove(reg *registration) {
	_, _ = unix.Kevent(w.kq, []unix.Kevent_t{{Ident: reg.event.ident, Filter: reg.event.filter, Flags: unix.EV_DELETE}}, nil, nil)
	delete(w.watches, reg.name)
	delete(w.events, reg.event)
	if reg.file != nil {
		reg.file.Close()
	}
	w.retired = append(w.retired, reg.generation)
}

// Called only between delivered batches, never while classifying one. Directory
// watches are established before any title-file open/read handshake.
func (w *nativeWatcher) syncWatches() {
	wanted := make(map[string]bool)
	for key, b := range w.b.procs {
		name := procWatchName(key)
		wanted[name] = true
		if _, err := w.add(name, "", "proc", key); err != nil {
			w.b.exit(key)
			continue
		}
		if b.root == "" {
			continue
		}
		for _, dir := range []string{"annotations", "presence"} {
			path := filepath.Join(b.root, dir)
			wanted[path] = true
			_, _ = w.add(path, path, "directory", procKey{})
		}
		if b.log != "" {
			name = logWatchName(key)
			wanted[name] = true
			_, _ = w.add(name, b.log, "log", key)
		}
		if b.uuid != "" {
			wanted[filepath.Join(b.root, "annotations", b.uuid+".pbtxt")] = true
		}
	}
	for name, reg := range w.watches {
		if !wanted[name] {
			w.remove(reg)
		}
	}
	for key := range w.pending {
		if w.b.procs[key] == nil {
			delete(w.pending, key)
		}
	}
}

func (w *nativeWatcher) callHook(stage, path string) {
	if w.hook != nil {
		w.hook(stage, path)
	}
}

// Parent arm -> file arm/fstat -> independent O_NOFOLLOW read/fstat -> path
// re-check. A replace in any gap either retries here or leaves a queued parent
// event. A surviving file cannot become silently unwatched after a race.
func (w *nativeWatcher) title(root, uuid string) string {
	if root == "" || uuid == "" {
		return ""
	}
	dir := filepath.Join(root, "annotations")
	if _, err := w.add(dir, dir, "directory", procKey{}); err != nil {
		return ""
	}
	path := filepath.Join(dir, uuid+".pbtxt")
	for attempt := 0; attempt < 3; attempt++ {
		w.callHook("before-open", path)
		if old := w.watches[path]; old != nil {
			w.remove(old)
		}
		watched, err := w.add(path, path, "title", procKey{})
		if err != nil {
			return ""
		}
		w.callHook("before-read", path)
		title, readInfo, readErr := readTitle(path)
		w.callHook("before-recheck", path)
		current, statErr := os.Lstat(path)
		if readInfo != nil && statErr == nil && os.SameFile(watched.info, readInfo) && os.SameFile(readInfo, current) {
			if readErr == nil {
				return title
			}
			return ""
		}
		w.remove(watched)
		if errors.Is(statErr, os.ErrNotExist) {
			return ""
		}
	}
	return ""
}
func (w *nativeWatcher) readBinding(key procKey) {
	if b := w.b.procs[key]; b != nil {
		b.title = ""
		if w.watches[procWatchName(key)] != nil && w.watches[filepath.Join(b.root, "presence")] != nil &&
			w.watches[filepath.Join(b.root, "annotations")] != nil &&
			(b.log == "" || w.watches[logWatchName(key)] != nil) {
			b.title = w.title(b.root, b.uuid)
		}
	}
}
func (w *nativeWatcher) publish(notify bool) {
	next := w.b.snapshot()
	old := w.s.view.Swap(next)
	// Only the public title projection wakes catalog consumers, never merely
	// re-observing a lock/log or a negative cached signature.
	if notify && !w.s.stop.Load() && !maps.Equal(old.titles, next.titles) && w.onChange != nil {
		w.onChange()
	}
}
func (w *nativeWatcher) enqueue(key procKey, flags int, now time.Time) {
	if w.b.procs[key] == nil {
		return
	}
	pending, exists := w.pending[key]
	if !exists {
		pending.due = now.Add(mergeWindow)
	}
	pending.flags |= flags // fixed first-event deadline: continuous writes cannot starve it
	w.pending[key] = pending
}
func (w *nativeWatcher) timeout(now time.Time) *unix.Timespec {
	var first time.Time
	for _, p := range w.pending {
		if first.IsZero() || p.due.Before(first) {
			first = p.due
		}
	}
	if first.IsZero() {
		return nil
	}
	delay := first.Sub(now)
	if delay < 0 {
		delay = 0
	}
	timeout := unix.NsecToTimespec(delay.Nanoseconds())
	return &timeout
}

// processBatch first validates generation tokens and collects actions. No
// descriptor is closed/re-armed until every event in this batch was classified.
func (w *nativeWatcher) processBatch(events []unix.Kevent_t, now time.Time) {
	exits := make(map[procKey]bool)
	work := make(map[procKey]int)
	for _, event := range events {
		reg := w.events[watchKey{event.Filter, event.Ident}]
		if reg == nil || event.Udata != (*byte)(unsafe.Pointer(reg.generation)) {
			continue
		}
		if reg.kind == "proc" {
			if event.Fflags&unix.NOTE_EXIT != 0 || event.Flags&unix.EV_ERROR != 0 {
				exits[reg.key] = true
			}
			continue
		}
		for key, b := range w.b.procs {
			switch reg.kind {
			case "log":
				if key == reg.key {
					work[key] |= refreshFiles | refreshTitle
				}
			case "directory":
				if filepath.Dir(reg.path) == b.root {
					work[key] |= refreshTitle
					if filepath.Base(reg.path) == "presence" {
						work[key] |= refreshFiles
					}
				}
			case "title":
				if reg.path == filepath.Join(b.root, "annotations", b.uuid+".pbtxt") {
					work[key] |= refreshTitle
				}
			}
		}
	}
	w.retired = nil
	for key := range exits {
		w.b.exit(key)
	}
	if len(exits) > 0 {
		w.syncWatches()
		w.publish(true)
	}
	for key, flags := range work {
		w.enqueue(key, flags, now)
	}
}
func (w *nativeWatcher) refreshDue(now time.Time) {
	var ready []procKey
	dirty := false
	for key, p := range w.pending {
		if now.Before(p.due) {
			continue
		}
		delete(w.pending, key)
		dirty = true
		b := w.b.procs[key]
		if b == nil {
			continue
		}
		if p.flags&refreshFiles != 0 {
			paths, err := w.b.source.files(key)
			if err != nil {
				w.b.retry(key)
				continue
			} // retain last-good authority and every listener
			*b = bindingFromFiles(paths)
		}
		ready = append(ready, key)
	}
	if !dirty {
		return
	}
	w.syncWatches()
	for _, key := range ready {
		w.readBinding(key)
	}
	w.syncWatches()
	w.publish(true)
}
func (w *nativeWatcher) requests() {
	for handled := 0; handled < cap(w.s.requests); handled++ {
		select {
		case request := <-w.s.requests:
			fresh := w.b.reconcile(request.panes, request.observations)
			w.syncWatches()
			for _, key := range fresh {
				w.readBinding(key)
			}
			w.syncWatches()
			w.publish(false)
			out := make(map[string]string)
			view := w.s.view.Load()
			for _, p := range request.panes {
				if title := view.titles[paneRef(p)]; title != "" {
					out[paneRef(p)] = title
				}
			}
			request.done <- out
		default:
			return
		}
	}
}
func (w *nativeWatcher) run() {
	defer func() {
		w.b.refs = make(map[string]refBinding)
		w.b.procs = make(map[procKey]*binding)
		w.publish(true)
		for _, reg := range w.watches {
			w.remove(reg)
		}
		w.s.wakeMu.Lock()
		w.s.wake = nil
		unix.Close(w.kq)
		w.s.wakeMu.Unlock()
		w.s.stop.Store(true)
		close(w.s.done)
	}()
	var events [128]unix.Kevent_t
	for !w.s.stop.Load() {
		n, err := unix.Kevent(w.kq, nil, events[:], w.timeout(time.Now()))
		if err == unix.EINTR {
			continue
		}
		if err != nil {
			w.log.Warn("agyname: event wait failed", "err", err)
			return
		}
		w.processBatch(events[:n], time.Now())
		w.requests()
		w.refreshDue(time.Now())
	}
}
