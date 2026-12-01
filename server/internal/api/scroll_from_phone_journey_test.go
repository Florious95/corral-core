package api

// scroll_from_phone_journey_test.go: the white-box journey for "scrolling from
// the phone never puts a pane into tmux copy mode" (ruling 2026-11-30). One
// isolated tmux server holds three panes — a 40x10 pane that printed 160
// numbered rows, a vim pane with mouse tracking on, and a third pane the client
// never subscribes — wired to the real API server and a real WebSocket client.
// Every mode check reads tmux's own #{pane_in_mode} independently.

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/agentmirror/agentmirror/internal/discovery"
	"github.com/agentmirror/agentmirror/internal/protocol"
)

// journeyEnv is one isolated tmux server with three panes and the API server
// wired to all three.
type journeyEnv struct {
	*tmuxEnv
	plain, mouse, other string // pane ids
}

func (j *journeyEnv) refOf(paneID string) string { return j.sock + "\x1f" + paneID }

func startJourneyEnv(t *testing.T, plainCmd string) *journeyEnv {
	t.Helper()
	dir, err := os.MkdirTemp("", "wsj")
	if err != nil {
		t.Fatalf("MkdirTemp: %v", err)
	}
	sock := filepath.Join(dir, "sock")
	env := scrubbedEnv()
	name := fmt.Sprintf("wsj%d", atomic.AddUint64(&tmuxSeq, 1))
	t.Cleanup(func() {
		_, _ = runTmuxCmd(env, sock, "kill-server")
		_ = os.RemoveAll(dir)
	})
	if out, err := runTmuxCmd(env, sock, "new-session", "-d", "-x", "40", "-y", "10", "-s", name, "-c", t.TempDir(), plainCmd); err != nil {
		t.Fatalf("new-session: %v\n%s", err, out)
	}
	for _, cmd := range []string{"vim -c 'set mouse=a' /dev/null", "sh"} {
		if out, err := runTmuxCmd(env, sock, "new-window", "-t", name, "-c", t.TempDir(), cmd); err != nil {
			t.Fatalf("new-window %q: %v\n%s", cmd, err, out)
		}
	}
	out, err := runTmuxCmd(env, sock, "list-panes", "-s", "-t", name, "-F", "#{pane_id}")
	if err != nil {
		t.Fatalf("list panes: %v\n%s", err, out)
	}
	ids := strings.Fields(out)
	if len(ids) != 3 {
		t.Fatalf("pane ids = %q, want 3", ids)
	}
	panes := make([]discovery.Pane, 0, len(ids))
	for i, id := range ids {
		panes = append(panes, discovery.Pane{Socket: sock, Session: name, PaneID: id, CWD: "/ws/journey", Command: []string{"sh", "vim", "sh"}[i], Width: 40, Height: 10})
	}
	md := &mutableDiscoverer{model: &discovery.Model{Workspaces: []discovery.Workspace{{CWD: "/ws/journey", Panes: panes}}}}
	e := startWS(t, Options{Token: "test-token", Discoverer: md})
	e.auth()
	return &journeyEnv{
		tmuxEnv: &tmuxEnv{t: t, sock: sock, paneID: ids[0], env: env, wsEnv: e},
		plain:   ids[0], mouse: ids[1], other: ids[2],
	}
}

// subscribeAndSnapshot subscribes ref at 40x10 and waits for its snapshot.
func (j *journeyEnv) subscribeAndSnapshot(t *testing.T, ref string) {
	t.Helper()
	j.wsEnv.sendFrame(&protocol.Subscribe{Ref: ref, Rows: 10, Cols: 40})
	collectUntil(t, j.wsEnv, "subscribe snapshot", func(ev wireEvent) bool {
		return ev.binary != nil && ev.binary.Kind == protocol.KindSnapshot && ev.binary.Ref == ref
	})
}

// requireNoModeFrame fails if any pane_mode_changed frame is among events.
func requireNoModeFrame(t *testing.T, step string, events []wireEvent) {
	t.Helper()
	if pmc := paneModeFrames(t, events); len(pmc) != 0 {
		t.Fatalf("%s: got pane_mode_changed %+v, want none", step, pmc)
	}
}

// wheelDispatches returns the logged tmux invocations that dispatch wheel
// bytes: a direct send-keys -H, or a guarded if-shell whose command is one.
func wheelDispatches(t *testing.T, logPath string) []string {
	t.Helper()
	data, err := os.ReadFile(logPath)
	if err != nil && !os.IsNotExist(err) {
		t.Fatalf("read tmux log: %v", err)
	}
	var out []string
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if strings.Contains(line, "send-keys -H") {
			out = append(out, strings.ReplaceAll(line, "'", ""))
		}
	}
	return out
}

func TestScrollFromPhoneNeverEntersCopyModeJourney(t *testing.T) {
	fixture := newScrollFixture(t)
	j := startJourneyEnv(t, fixture.command)
	plainRef, mouseRef, otherRef := j.refOf(j.plain), j.refOf(j.mouse), j.refOf(j.other)

	// Step 1: subscribe the plain and vim panes at 40x10; the plain pane prints
	// its 160 numbered rows; vim turns mouse tracking on.
	j.subscribeAndSnapshot(t, plainRef)
	j.subscribeAndSnapshot(t, mouseRef)
	if err := os.WriteFile(fixture.ready, []byte("go\n"), 0o600); err != nil {
		t.Fatalf("start scroll fixture: %v", err)
	}
	deadline := time.Now().Add(3 * time.Second)
	for {
		if _, err := os.Stat(fixture.done); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("scroll fixture did not finish emitting rows")
		}
		time.Sleep(10 * time.Millisecond)
	}
	waitForStableFixtureRows(t, j.tmuxEnv)
	deadline = time.Now().Add(3 * time.Second)
	for paneFormat(t, j.tmuxEnv, j.mouse, "#{mouse_any_flag}") != "1" {
		if time.Now().After(deadline) {
			t.Skip("vim did not enable mouse tracking; the mouse-app steps cannot run")
		}
		time.Sleep(50 * time.Millisecond)
	}

	// Step 2: scroll the plain pane up by 1, then 3: it stays out of copy mode
	// and no pane_mode_changed is sent.
	for i, delta := range []int32{-1, -3} {
		j.wsEnv.sendFrame(&protocol.ScrollWheel{Ref: plainRef, Delta: delta})
		requireNoModeFrame(t, fmt.Sprintf("step 2 delta=%d", delta), scrollFence(t, j.tmuxEnv, plainRef, uint32(10+i)))
		if got := paneFormat(t, j.tmuxEnv, j.plain, "#{pane_in_mode}"); got != "0" {
			t.Fatalf("step 2 delta=%d: plain pane_in_mode = %q, want 0", delta, got)
		}
	}

	// Step 3: with a recording tmux wrapper on PATH, scroll the vim pane up by
	// 2: one dispatch of send-keys -H carrying two SGR wheel-up reports, and
	// the pane stays out of copy mode.
	realTmux, err := exec.LookPath("tmux")
	if err != nil {
		t.Fatalf("tmux: %v", err)
	}
	wrapDir := t.TempDir()
	logPath := filepath.Join(wrapDir, "tmux.log")
	// Only the server's own tmux calls carry JOURNEY_TMUX_LOG; the test's
	// independent tmux reads use the environment captured before it was set.
	wrapper := "#!/bin/sh\n[ -z \"$JOURNEY_TMUX_LOG\" ] || echo \"$@\" >> \"$JOURNEY_TMUX_LOG\"\nexec " + realTmux + " \"$@\"\n"
	if err := os.WriteFile(filepath.Join(wrapDir, "tmux"), []byte(wrapper), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("JOURNEY_TMUX_LOG", logPath)
	t.Setenv("PATH", wrapDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	j.wsEnv.sendFrame(&protocol.ScrollWheel{Ref: mouseRef, Delta: -2})
	requireNoModeFrame(t, "step 3", scrollFence(t, j.tmuxEnv, mouseRef, 20))
	up := "1b 5b 3c 36 34 3b 31 3b 31 4d"
	dispatches := wheelDispatches(t, logPath)
	if len(dispatches) != 1 || !strings.Contains(dispatches[0], "send-keys -H -t "+j.mouse+" "+up+" "+up) {
		t.Fatalf("step 3: wheel dispatches = %q, want one send-keys -H -t %s carrying two wheel-up reports", dispatches, j.mouse)
	}
	if got := paneFormat(t, j.tmuxEnv, j.mouse, "#{pane_in_mode}"); got != "0" {
		t.Fatalf("step 3: vim pane_in_mode = %q, want 0", got)
	}

	// Step 3b: the vim pane put into copy mode at the desk reports both mouse
	// tracking and the mode; a phone scroll must leave it in that mode (raw
	// wheel bytes would make tmux leave copy mode).
	if _, err := runTmuxCmd(j.env, j.sock, "copy-mode", "-t", j.mouse); err != nil {
		t.Fatalf("step 3b: enter copy-mode: %v", err)
	}
	if got := paneFormat(t, j.tmuxEnv, j.mouse, "#{mouse_any_flag} #{pane_in_mode}"); got != "1 1" {
		t.Fatalf("step 3b precondition: mouse_any_flag/pane_in_mode = %q, want \"1 1\"", got)
	}
	for i, delta := range []int32{-2, 2} {
		j.wsEnv.sendFrame(&protocol.ScrollWheel{Ref: mouseRef, Delta: delta})
		requireNoModeFrame(t, fmt.Sprintf("step 3b delta=%d", delta), scrollFence(t, j.tmuxEnv, mouseRef, uint32(30+i)))
		if got := paneFormat(t, j.tmuxEnv, j.mouse, "#{pane_in_mode}"); got != "1" {
			t.Fatalf("step 3b delta=%d: vim pane_in_mode = %q, want 1 (unchanged)", delta, got)
		}
	}

	// Step 4: history above the plain pane's screen is read through scrollback.
	j.wsEnv.sendFrame(&protocol.Scrollback{ReqID: 40, Ref: plainRef, FromLine: -20, Count: 10})
	events := collectUntil(t, j.wsEnv, "scrollback page", func(ev wireEvent) bool {
		return ev.binary != nil && ev.binary.Kind == protocol.KindScrollback && ev.binary.ReqID == 40
	})
	requireNoModeFrame(t, "step 4", events)
	page := events[len(events)-1].binary
	if page.Ref != plainRef || page.FromLine != -20 || page.LineCount != 10 {
		t.Fatalf("step 4: page ref=%q from=%d lines=%d, want %q/-20/10", page.Ref, page.FromLine, page.LineCount, plainRef)
	}
	want, err := runTmuxCmd(j.env, j.sock, "capture-pane", "-p", "-t", j.plain, "-S", "-20", "-E", "-11")
	if err != nil {
		t.Fatalf("step 4: oracle capture: %v\n%s", err, want)
	}
	want = strings.TrimRight(want, "\n")
	if string(page.Data) != want {
		t.Fatalf("step 4: page = %q, want %q", page.Data, want)
	}
	for _, row := range strings.Split(want, "\n") {
		if !strings.HasPrefix(row, "I14ROW") {
			t.Fatalf("step 4: page row %q is not a numbered history row", row)
		}
	}

	// Step 5: a message typed after scrolling reaches the plain pane with no
	// mode to leave.
	j.wsEnv.sendFrame(&protocol.Input{ReqID: 50, Ref: plainRef, Text: "x"})
	events = collectUntil(t, j.wsEnv, "input_ack", isInputAck(50))
	requireNoModeFrame(t, "step 5", events)
	if ack := inputAckIn(t, events, 50); !ack.OK {
		t.Fatalf("step 5: input_ack = %+v, want ok", ack)
	}

	// Step 6: a scroll on a ref this client never subscribed is refused.
	j.wsEnv.sendFrame(&protocol.ScrollWheel{Ref: otherRef, Delta: -1})
	events = collectUntil(t, j.wsEnv, "error frame", func(ev wireEvent) bool {
		return ev.control != nil && ev.control.Type == string(protocol.TypeError)
	})
	var ef protocol.ErrorFrame
	if err := json.Unmarshal(events[len(events)-1].control.Payload, &ef); err != nil {
		t.Fatalf("step 6: decode error frame: %v", err)
	}
	if ef.Code != protocol.ErrCodeSessionNotFound {
		t.Fatalf("step 6: error code = %q, want %q", ef.Code, protocol.ErrCodeSessionNotFound)
	}
	if got := paneFormat(t, j.tmuxEnv, j.other, "#{pane_in_mode}"); got != "0" {
		t.Fatalf("step 6: unsubscribed pane_in_mode = %q, want 0", got)
	}
}
