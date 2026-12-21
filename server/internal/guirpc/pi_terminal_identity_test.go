package guirpc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/agentmirror/agentmirror/internal/bridge"
	"github.com/agentmirror/agentmirror/internal/discovery"
)

type terminalFixture struct {
	t        *testing.T
	cwd      string
	store    string
	birth    time.Time
	births   map[int]time.Time // per-PID process start; f.birth otherwise
	channels map[int]string    // fresh lifecycle-channel session names; absent = no channel
	peers    []bridge.PiPeer
}

func newTerminalFixture(t *testing.T) *terminalFixture {
	t.Helper()
	root := t.TempDir()
	cwd := filepath.Join(root, "work")
	if err := os.MkdirAll(cwd, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PI_CODING_AGENT_DIR", filepath.Join(root, "agent"))
	encoded := strings.NewReplacer("/", "-", "\\", "-", ":", "-").Replace(strings.TrimLeft(filepath.Clean(cwd), "/\\"))
	f := &terminalFixture{t: t, cwd: cwd, store: filepath.Join(root, "agent", "sessions", "--"+encoded+"--"), birth: time.Now().Add(-time.Minute),
		births: map[int]time.Time{}, channels: map[int]string{}}
	if err := os.MkdirAll(f.store, 0o700); err != nil {
		t.Fatal(err)
	}
	oldPeers, oldBirth, oldChannel := piPeers, processBirth, piChannel
	piPeers = func(context.Context, string, int) ([]bridge.PiPeer, error) { return f.peers, nil }
	processBirth = func(pid int) (time.Time, error) {
		if at, ok := f.births[pid]; ok {
			return at, nil
		}
		return f.birth, nil
	}
	piChannel = func(pid int, _ time.Time) (string, bool) { name, ok := f.channels[pid]; return name, ok }
	t.Cleanup(func() { piPeers, processBirth, piChannel = oldPeers, oldBirth, oldChannel })
	return f
}

// session writes one Pi session file whose last write is at.
func (f *terminalFixture) session(id string, at time.Time) string {
	return f.named(id, time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC), at, "")
}

// named writes one Pi session file created at created, last written at at, named name.
func (f *terminalFixture) named(id string, created, at time.Time, name string) string {
	f.t.Helper()
	stamp := created.UTC().Format("2006-01-02T15:04:05.000Z")
	head, _ := json.Marshal(map[string]any{"type": "session", "version": 3, "id": id, "timestamp": stamp, "cwd": f.cwd})
	data := append(head, '\n')
	if name != "" {
		info, _ := json.Marshal(map[string]any{"type": "session_info", "id": "i1", "timestamp": stamp, "name": name})
		data = append(append(data, info...), '\n')
	}
	path := filepath.Join(f.store, strings.NewReplacer(":", "-", ".", "-").Replace(stamp)+"_"+id+".jsonl")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		f.t.Fatal(err)
	}
	if err := os.Chtimes(path, at, at); err != nil {
		f.t.Fatal(err)
	}
	return path
}

func (f *terminalFixture) resolve(args ...string) (piTerminalIdentity, error) {
	return f.resolveAs(4242, "", args...)
}

func (f *terminalFixture) resolveAs(pid int, reported string, args ...string) (piTerminalIdentity, error) {
	s := &session{pane: discovery.Pane{CWD: f.cwd}}
	return s.resolvePiTerminal(context.Background(), bridge.NativeProcess{PID: pid, Provider: "pi", Mode: ModeTUI, Args: append([]string{"pi"}, args...)}, reported)
}

func TestPiTerminalIdentityFromTheOnlySessionWrittenSinceLaunch(t *testing.T) {
	f := newTerminalFixture(t)
	f.session("old", f.birth.Add(-time.Hour))
	file := f.session("live", f.birth.Add(10*time.Second))
	got, err := f.resolve()
	if err != nil || got.id != "live" || got.file != file || got.fresh {
		t.Fatalf("identity=%+v err=%v", got, err)
	}
}

// A long-running TUI moves through sessions with /new, /resume and /fork: the one it
// holds is the one it wrote last, even with older and peer-owned sessions around it.
func TestPiTerminalIdentityTakesTheLastSessionWrittenSinceLaunch(t *testing.T) {
	f := newTerminalFixture(t)
	f.session("before", f.birth.Add(-time.Hour))
	f.session("left", f.birth.Add(time.Second))
	live := f.session("live", f.birth.Add(3*time.Second))
	f.session("between", f.birth.Add(2*time.Second))
	got, err := f.resolve()
	if err != nil || got.id != "live" || got.file != live {
		t.Fatalf("identity=%+v err=%v", got, err)
	}
	if got, err = f.resolve("--continue"); err != nil || got.id != "live" {
		t.Fatalf("continue identity=%+v err=%v", got, err)
	}
	// A newer session a live peer selected is not this terminal's.
	peerFile := f.session("peer", f.birth.Add(4*time.Second))
	f.peers = []bridge.PiPeer{{PID: 7, Args: []string{"pi", "--session", peerFile}}}
	if got, err = f.resolve(); err != nil || got.id != "live" {
		t.Fatalf("with peer identity=%+v err=%v", got, err)
	}
}

// Several Pi processes in one working directory is the normal workflow: a peer
// nothing accounts for never blocks a conversion.
func TestPiTerminalIdentityNeverRefusesForPeers(t *testing.T) {
	f := newTerminalFixture(t)
	f.session("a", f.birth.Add(time.Second))
	f.peers = []bridge.PiPeer{{PID: 7}} // erased argv, no channel
	f.births[7] = f.birth.Add(-time.Hour)
	if got, err := f.resolve(); err != nil || got.id != "a" {
		t.Fatalf("identity=%+v err=%v", got, err)
	}
	f.session("b", f.birth.Add(2*time.Second))
	if got, err := f.resolve(); err != nil || got.id != "b" {
		t.Fatalf("newest since launch=%+v err=%v", got, err)
	}
	// The session its own launch created outranks a newer one an unaccounted peer may hold.
	mine := f.named("mine", f.birth.Add(700*time.Millisecond), f.birth.Add(time.Second), "")
	f.session("c", f.birth.Add(3*time.Second))
	if got, err := f.resolve(); err != nil || got.file != mine {
		t.Fatalf("own launch session=%+v err=%v", got, err)
	}
	piPeers = func(context.Context, string, int) ([]bridge.PiPeer, error) {
		return nil, errors.New("process table unavailable")
	}
	if got, err := f.resolve(); err != nil || got.file != mine {
		t.Fatalf("without the process table=%+v err=%v", got, err)
	}
	if _, err := f.resolve("--no-session"); err == nil {
		t.Fatal("an in-memory session has nothing to resume")
	}
}

func TestPiTerminalIdentityPickerWithNothingWrittenRefuses(t *testing.T) {
	f := newTerminalFixture(t)
	f.session("old", f.birth.Add(-time.Hour))
	if _, err := f.resolve("-r"); err == nil {
		t.Fatal("a picker launch with nothing written cannot name its session")
	}
}

func TestPiTerminalIdentityExcludesSessionsPeersAccountFor(t *testing.T) {
	f := newTerminalFixture(t)
	peerFile := f.session("peer", f.birth.Add(time.Second))
	mine := f.session("mine", f.birth.Add(2*time.Second))
	f.peers = []bridge.PiPeer{{PID: 7, Args: []string{"pi", "--session", peerFile}}}
	got, err := f.resolve()
	if err != nil || got.id != "mine" || got.file != mine {
		t.Fatalf("identity=%+v err=%v", got, err)
	}
	// The same, when the peer is a structured Pi this daemon bridges.
	f.peers = []bridge.PiPeer{{PID: 8}}
	s := &session{pane: discovery.Pane{CWD: f.cwd}, bridgedPi: func() map[int]string { return map[int]string{8: peerFile} }}
	got, err = s.resolvePiTerminal(context.Background(), bridge.NativeProcess{PID: 4242, Provider: "pi", Mode: ModeTUI, Args: []string{"pi"}}, "")
	if err != nil || got.id != "mine" {
		t.Fatalf("bridged peer identity=%+v err=%v", got, err)
	}
	// Both already hold a session they both selected; replacing this one adds no writer.
	f = newTerminalFixture(t)
	peerFile = f.session("peer", f.birth.Add(time.Second))
	f.peers = []bridge.PiPeer{{PID: 7, Args: []string{"pi", "--session", peerFile}}}
	if got, err = f.resolve("--session", peerFile); err != nil || got.file != peerFile {
		t.Fatalf("shared selection=%+v err=%v", got, err)
	}
}

// The 2026-10-25 workspace that refused on a real phone: three shell-typed Pi
// TUIs (argv erased) share one cwd. Each converts to the session it holds.
func TestPiTerminalIdentityAmongErasedPeersInOneWorkspace(t *testing.T) {
	f := newTerminalFixture(t)
	base := time.Now().Add(-4 * time.Hour)
	const fresh, resumed, reopened = 47680, 34140, 92484
	f.births = map[int]time.Time{fresh: base, resumed: base.Add(164 * time.Minute), reopened: base.Add(183 * time.Minute)}
	f.channels = map[int]string{fresh: "", resumed: "分析全局 Skill", reopened: "测试"}
	f.named("old-test", base.Add(-7*time.Hour), base.Add(-6*time.Hour), "测试")
	f.named("older", base.Add(-30*time.Hour), base.Add(-29*time.Hour), "")
	skill := f.named("skill", base.Add(-25*time.Minute), f.births[resumed].Add(170*time.Second), "分析全局 Skill")
	own := f.named("own", base.Add(664*time.Millisecond), base.Add(77*time.Minute), "")
	test := f.named("test", f.births[reopened].Add(-18*time.Second), f.births[reopened].Add(350*time.Millisecond), "测试")
	want := map[int]string{fresh: own, resumed: skill, reopened: test}
	resolveAll := func(label string) {
		t.Helper()
		for pid, file := range want {
			f.peers = nil
			for other := range want {
				if other != pid {
					f.peers = append(f.peers, bridge.PiPeer{PID: other})
				}
			}
			if got, err := f.resolveAs(pid, ""); err != nil || got.file != file {
				t.Fatalf("%s pid %d: identity=%+v err=%v want %s", label, pid, got, err, filepath.Base(file))
			}
		}
	}
	resolveAll("with channels")
	// The pane this daemon reopened in its TUI keeps that session (launch recorded).
	if got, err := f.resolveAs(reopened, "", "--session", test); err != nil || got.file != test {
		t.Fatalf("recorded launch=%+v err=%v", got, err)
	}
	// Without the lifecycle extension, launch evidence still places the fresh and reopened panes.
	f.channels = map[int]string{}
	delete(want, resumed)
	resolveAll("without channels")
}

// A TUI this bridge launched keeps the session it reported until evidence shows it moved.
func TestPiTerminalIdentityKeepsTheReportedSession(t *testing.T) {
	f := newTerminalFixture(t)
	f.session("mine", f.birth.Add(-time.Hour))
	f.session("peer", f.birth.Add(time.Second))
	f.peers = []bridge.PiPeer{{PID: 7}}
	f.births[7] = f.birth.Add(-time.Hour)
	if got, err := f.resolveAs(4242, "mine"); err != nil || got.id != "mine" {
		t.Fatalf("a peer writing must not move it: %+v err=%v", got, err)
	}
	// Alone in the directory, a session written since launch is its /new or /resume.
	f.peers = nil
	if got, err := f.resolveAs(4242, "mine"); err != nil || got.id != "peer" {
		t.Fatalf("moved identity=%+v err=%v", got, err)
	}
	if got, err := f.resolveAs(4242, "unwritten"); err != nil || got.id != "peer" {
		t.Fatalf("unwritten moved identity=%+v err=%v", got, err)
	}
	f.peers = []bridge.PiPeer{{PID: 7}}
	if got, err := f.resolveAs(4242, "unwritten"); err != nil || !got.explicitID || got.id != "unwritten" {
		t.Fatalf("unwritten reported=%+v err=%v", got, err)
	}
	// Its published name says it now holds another session.
	f.channels[4242] = "next"
	next := f.named("next", f.birth.Add(-2*time.Hour), f.birth.Add(2*time.Second), "next")
	if got, err := f.resolveAs(4242, "mine"); err != nil || got.file != next {
		t.Fatalf("renamed identity=%+v err=%v", got, err)
	}
}

func TestPiChannelNameAcceptsOnlyAFreshRecordOfThisProcess(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("NODEPROBE_PI_ACTIVITY_DIR", dir)
	birth := time.Now().Add(-time.Minute)
	write := func(pid int, name any, updated time.Time) {
		t.Helper()
		data, _ := json.Marshal(map[string]any{"schema_version": 2, "provider": "pi", "pid": pid, "session_name": name, "updated_at_ms": updated.UnixMilli()})
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprint(pid)+".json"), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(11, "测试\n", time.Now())
	if name, ok := piChannelName(11, birth); !ok || name != "测试" {
		t.Fatalf("fresh record name=%q ok=%v", name, ok)
	}
	write(12, nil, time.Now())
	if name, ok := piChannelName(12, birth); !ok || name != "" {
		t.Fatalf("unnamed record name=%q ok=%v", name, ok)
	}
	write(13, "x", time.Now().Add(-10*time.Second))
	write(14, "x", birth.Add(-time.Second))
	for _, pid := range []int{13, 14, 15} {
		if _, ok := piChannelName(pid, birth); ok {
			t.Fatalf("pid %d: stale, pre-birth or missing record accepted", pid)
		}
	}
	write(16, "x", time.Now())
	if err := os.Rename(filepath.Join(dir, "16.json"), filepath.Join(dir, "17.json")); err != nil {
		t.Fatal(err)
	}
	if _, ok := piChannelName(17, birth); ok {
		t.Fatal("another process's record accepted")
	}
}

func TestPiTerminalIdentityFreshContinueAndExplicit(t *testing.T) {
	f := newTerminalFixture(t)
	f.session("older", f.birth.Add(-2*time.Hour))
	newest := f.session("newest", f.birth.Add(-time.Hour))
	if got, err := f.resolve(); err != nil || !got.fresh {
		t.Fatalf("nothing written since launch is a fresh session: %+v err=%v", got, err)
	}
	if got, err := f.resolve("--continue"); err != nil || got.id != "newest" || got.file != newest {
		t.Fatalf("continue identity=%+v err=%v", got, err)
	}
	if got, err := f.resolve("--session", "newe"); err != nil || got.id != "newest" {
		t.Fatalf("unique partial id=%+v err=%v", got, err)
	}
	if got, err := f.resolve("--session-id", "brand-new"); err != nil || !got.explicitID || got.id != "brand-new" || got.file != "" {
		t.Fatalf("explicit unwritten id=%+v err=%v", got, err)
	}
	if _, err := f.resolve("--session-id", "-bad-"); err == nil {
		t.Fatal("an invalid explicit id must refuse")
	}
}
