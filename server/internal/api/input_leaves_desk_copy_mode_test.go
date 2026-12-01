package api

// input_leaves_desk_copy_mode_test.go: the input path's leave-a-mode step. A
// pane can be put into tmux copy mode at the desk; the server itself never
// enters a mode (ruling 2026-11-30). When the phone then sends input, the
// server leaves that mode first, sends exactly one pane_mode_changed
// {in_copy_mode:false} and a snapshot of the normal screen, then delivers the
// input. The expected bytes are read independently from tmux.
//
// Formerly scroll_visible_window_red_test.go, which also pinned copy-mode
// scrolling from the phone (TestScrollWheelPushesExactCopyModeWindow,
// TestScrollWheelDownRestoresNormalScreen); those are retired with the ruling —
// see TestScrollWheelBareShellNeverEntersCopyMode and
// TestScrollWheelLeavesDeskCopyModeUntouched in scroll_api_test.go.

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/agentmirror/agentmirror/internal/protocol"
)

type copyWindowMeta struct {
	inMode         bool
	scrollPosition int
	copyCursorX    int
	copyCursorY    int
	paneHeight     int
}

func readCopyWindowMeta(t *testing.T, te *tmuxEnv) copyWindowMeta {
	t.Helper()
	// Select copy-mode coordinates only while in copy-mode. tmux leaves
	// scroll_position/copy_cursor_* empty or stale on some normal-screen paths;
	// ordinary cursor coordinates and offset zero are the independent normal
	// snapshot oracle.
	out, err := runTmuxCmd(te.env, te.sock, "display-message", "-p", "-t", te.paneID,
		"#{pane_in_mode}|#{?pane_in_mode,#{scroll_position},0}|#{?pane_in_mode,#{copy_cursor_x},#{cursor_x}}|#{?pane_in_mode,#{copy_cursor_y},#{cursor_y}}|#{pane_height}")
	if err != nil {
		t.Fatalf("copy-window metadata: %v\n%s", err, out)
	}
	parts := strings.Split(strings.TrimSpace(out), "|")
	if len(parts) != 5 {
		t.Fatalf("copy-window metadata fields=%d, want 5: %q", len(parts), out)
	}
	parse := func(name, value string) int {
		n, err := strconv.Atoi(value)
		if err != nil {
			t.Fatalf("copy-window %s=%q: %v", name, value, err)
		}
		return n
	}
	return copyWindowMeta{
		inMode:         parse("pane_in_mode", parts[0]) == 1,
		scrollPosition: parse("scroll_position", parts[1]),
		copyCursorX:    parse("copy_cursor_x/cursor_x", parts[2]),
		copyCursorY:    parse("copy_cursor_y/cursor_y", parts[3]),
		paneHeight:     parse("pane_height", parts[4]),
	}
}

func expectedSnapshot(t *testing.T, te *tmuxEnv, m copyWindowMeta) []byte {
	t.Helper()
	if m.paneHeight <= 0 || m.copyCursorX < 0 || m.copyCursorY < 0 || m.copyCursorY >= m.paneHeight {
		t.Fatalf("invalid cursor/height metadata: %+v", m)
	}
	args := []string{"capture-pane", "-e", "-p", "-t", te.paneID}
	if m.inMode && m.scrollPosition <= 0 {
		t.Fatalf("expected positive scroll_position after scroll, got %+v", m)
	}
	// tmux's capture range is top-relative: start=-offset and end is
	// height-1-offset. Offset zero is the independent normal-screen range.
	args = append(args, "-S", strconv.Itoa(-m.scrollPosition), "-E",
		strconv.Itoa(m.paneHeight-1-m.scrollPosition))
	out, err := runTmuxCmd(te.env, te.sock, args...)
	if err != nil {
		t.Fatalf("snapshot capture (meta=%+v): %v\n%s", m, err, out)
	}
	data := bytes.TrimRight([]byte(out), "\n")
	// SnapshotAfterScroll preserves the existing snapshot cursor convention.
	return append(data, []byte(fmt.Sprintf("\x1b[%d;%dH", m.copyCursorY+1, m.copyCursorX+1))...)
}

type scrollFixture struct {
	command string
	ready   string
	done    string
	stop    string
}

func newScrollFixture(t *testing.T) scrollFixture {
	t.Helper()
	dir := t.TempDir()
	source := filepath.Join(dir, "emit.sh")
	ready := filepath.Join(dir, "ready")
	done := filepath.Join(dir, "done")
	stop := filepath.Join(dir, "stop")
	body := "#!/bin/sh\n"
	body += "while [ ! -e \"$PERF14_SCROLL_READY\" ]; do sleep 0.01; done\n"
	body += "stty -echo 2>/dev/null || true\n"
	body += "i=0\n"
	body += "while [ \"$i\" -lt 160 ]; do printf \"I14ROW%03d\\n\" \"$i\"; i=$((i+1)); done\n"
	body += "touch \"$PERF14_SCROLL_DONE\"\n"
	body += "while [ ! -e \"$PERF14_SCROLL_STOP\" ]; do sleep 0.05; done\n"
	if err := os.WriteFile(source, []byte(body), 0o700); err != nil {
		t.Fatalf("write scroll fixture: %v", err)
	}
	t.Setenv("PERF14_SCROLL_READY", ready)
	t.Setenv("PERF14_SCROLL_DONE", done)
	t.Setenv("PERF14_SCROLL_STOP", stop)
	t.Cleanup(func() { _ = os.WriteFile(stop, []byte("stop\n"), 0o600) })
	quote := func(s string) string { return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'" }
	return scrollFixture{command: "exec " + quote(source), ready: ready, done: done, stop: stop}
}

func startScrollEnv(t *testing.T) *tmuxEnv {
	t.Helper()
	fixture := newScrollFixture(t)
	te := startTmuxEnv(t, fixture.command)
	te.wsEnv.sendFrame(&protocol.Subscribe{Ref: te.ref(), Rows: 10, Cols: 40})
	initial := te.readBinaryFrame()
	if initial.Kind != protocol.KindSnapshot {
		t.Fatalf("initial frame kind=%d, want snapshot", initial.Kind)
	}
	if err := os.WriteFile(fixture.ready, []byte("go\n"), 0o600); err != nil {
		t.Fatalf("start scroll fixture: %v", err)
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(fixture.done); err == nil {
			waitForStableFixtureRows(t, te)
			return te
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("scroll fixture did not finish emitting rows")
	return nil
}

func waitForStableFixtureRows(t *testing.T, te *tmuxEnv) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	var previous string
	stable := 0
	for time.Now().Before(deadline) {
		out, err := runTmuxCmd(te.env, te.sock, "capture-pane", "-p", "-t", te.paneID)
		if err == nil && strings.Contains(out, "I14ROW159") {
			if out == previous {
				stable++
				if stable >= 2 {
					return
				}
			} else {
				previous = out
				stable = 1
			}
		} else {
			stable = 0
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("scroll fixture rows did not stabilize with terminal marker")
}

// TestInputExitCopyModePushesNormalScreen: a 40x10 pane put into copy mode five
// rows up by a tmux command, then text "x": the pane leaves copy mode, exactly
// one pane_mode_changed {in_copy_mode:false} is sent, the snapshot equals the
// normal screen with the normal cursor, and the input is acknowledged.
func TestInputExitCopyModePushesNormalScreen(t *testing.T) {
	te := startScrollEnv(t)
	if _, err := runTmuxCmd(te.env, te.sock, "copy-mode", "-e", "-t", te.paneID); err != nil {
		t.Fatalf("enter copy-mode: %v", err)
	}
	if meta := readCopyWindowMeta(t, te); !meta.inMode {
		t.Fatalf("fixture did not enter copy-mode: %+v", meta)
	}
	if _, err := runTmuxCmd(te.env, te.sock, "send-keys", "-X", "-N", "5", "-t", te.paneID, "scroll-up"); err != nil {
		t.Fatalf("position copy-mode history: %v", err)
	}
	if meta := readCopyWindowMeta(t, te); !meta.inMode || meta.scrollPosition <= 0 {
		t.Fatalf("fixture did not reach non-zero copy-mode history: %+v", meta)
	}

	te.wsEnv.sendFrame(&protocol.Input{ReqID: 1, Ref: te.ref(), Text: "x"})
	events := collectUntil(t, te.wsEnv, "input_ack", isInputAck(1))
	if ack := inputAckIn(t, events, 1); !ack.OK {
		t.Fatalf("input_ack = %+v, want ok", ack)
	}
	if pmc := paneModeFrames(t, events); len(pmc) != 1 || pmc[0].InCopyMode || pmc[0].Ref != te.ref() {
		t.Fatalf("pane_mode_changed frames = %+v, want exactly one {ref, in_copy_mode:false}", pmc)
	}
	var got *protocol.BinaryPayload
	for _, ev := range events {
		if ev.binary != nil && ev.binary.Kind == protocol.KindSnapshot {
			got = ev.binary
		}
	}
	if got == nil {
		t.Fatal("no snapshot of the normal screen before the input_ack")
	}
	meta := readCopyWindowMeta(t, te)
	if meta.inMode {
		t.Fatalf("input left pane in copy-mode: %+v", meta)
	}
	want := expectedSnapshot(t, te, meta)
	if got.Ref != te.ref() || !bytes.Equal(got.Data, want) {
		t.Fatalf("input exit snapshot does not equal normal screen (meta=%+v)\n got=%q\nwant=%q", meta, got.Data, want)
	}
}
