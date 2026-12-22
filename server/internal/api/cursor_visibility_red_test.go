package api

// cursor_visibility_red_test.go pins the real delivery contract for a TUI
// which hides its hardware caret (for example Cursor-like clients): a tmux
// cursor_flag is not present in capture-pane text, so the server must restore
// DECTCEM in the ANSI snapshot sent to the native client.

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/agentmirror/agentmirror/internal/protocol"
)

func TestSubscribeSnapshotRestoresHiddenHardwareCursor(t *testing.T) {
	te := startTmuxEnv(t, `sh -c "printf '\\033[?25l\\033]0;cursor-hidden-ready\\007'; sleep 300"`)
	time.Sleep(100 * time.Millisecond)
	assertCursorFlag(t, te, "0")
	te.wsEnv.sendFrame(&protocol.Subscribe{Ref: te.ref(), Rows: 24, Cols: 80})
	snapshot := te.readBinaryFrame()
	if snapshot.Kind != protocol.KindSnapshot {
		t.Fatalf("first frame kind = %d, want snapshot", snapshot.Kind)
	}
	if !bytes.Contains(snapshot.Data, []byte("\x1b[?25l")) {
		t.Fatalf("hidden cursor state was dropped from the snapshot ANSI: %q", snapshot.Data)
	}
}

func TestSubscribeSnapshotRestoresVisibleHardwareCursor(t *testing.T) {
	te := startTmuxEnv(t, `sh -c "printf '\\033[?25h\\033]0;cursor-visible-ready\\007'; sleep 300"`)
	time.Sleep(100 * time.Millisecond)
	assertCursorFlag(t, te, "1")
	te.wsEnv.sendFrame(&protocol.Subscribe{Ref: te.ref(), Rows: 24, Cols: 80})
	snapshot := te.readBinaryFrame()
	if snapshot.Kind != protocol.KindSnapshot {
		t.Fatalf("first frame kind = %d, want snapshot", snapshot.Kind)
	}
	if bytes.Contains(snapshot.Data, []byte("\x1b[?1049h")) {
		t.Fatal("main screen was incorrectly switched to alternate")
	}
	if !bytes.Contains(snapshot.Data, []byte("\x1b[?25h")) {
		t.Fatalf("visible cursor state was dropped from the snapshot ANSI: %q", snapshot.Data)
	}
}

func TestSubscribeSnapshotRestoresAlternateScreenBeforeContents(t *testing.T) {
	te := startTmuxEnv(t, `sh -c "printf '\\033[?1049h\\033[?1002h\\033[?1006h\\033[?25lALT\\033[3;6H'; sleep 300"`)
	for deadline := time.Now().Add(3 * time.Second); ; {
		flags, err := runTmuxCmd(te.env, te.sock, "display-message", "-p", "-t", te.paneID,
			"#{alternate_on}|#{mouse_button_flag}|#{mouse_sgr_flag}|#{cursor_flag}|#{cursor_x}|#{cursor_y}")
		if err == nil && strings.TrimSpace(flags) == "1|1|1|0|5|2" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("alternate fixture not ready: %q %v", flags, err)
		}
		time.Sleep(10 * time.Millisecond)
	}
	te.wsEnv.sendFrame(&protocol.Subscribe{Ref: te.ref(), Rows: 24, Cols: 80})
	frame := te.readBinaryFrame()
	want := "\x1b[?1049h\x1b[?1000h\x1b[?1002h\x1b[?1006h\x1b[?25lALT"
	if frame.Kind != protocol.KindSnapshot || !bytes.HasPrefix(frame.Data, []byte(want)) ||
		!bytes.HasSuffix(frame.Data, []byte("\x1b[3;6H")) {
		t.Fatalf("expected alternate, mouse, cursor visibility, content then CUP; got %.90q", frame.Data)
	}
}

func assertCursorFlag(t *testing.T, te *tmuxEnv, want string) {
	t.Helper()
	out, err := runTmuxCmd(te.env, te.sock, "display-message", "-p", "-t", te.paneID, "#{cursor_flag}")
	if err != nil {
		t.Fatalf("read cursor_flag: %v", err)
	}
	if got := strings.TrimSpace(out); got != want {
		t.Fatalf("tmux cursor_flag = %q, want %q", got, want)
	}
}
