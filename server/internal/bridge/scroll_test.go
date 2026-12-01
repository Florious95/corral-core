package bridge

// scroll_test.go: tests for InjectScroll, PaneInMode and ExitCopyMode.
// All tests use an isolated tmux socket (newTestTMUX) or a fake tmux binary —
// the production daemon and the user's tmux are never touched (bridge red line).
//
// Ruling 2026-11-30: no scroll-wheel event ever puts a pane into tmux copy
// mode or changes the mode a pane is in. A wheel event reaches a pane only as
// SGR-1006 bytes, and only when the program has mouse tracking on and the pane
// is not in a mode entered at the desk.
//
//   - mouse_any_flag=1, pane not in a mode → one send-keys -H carrying the SGR
//     wheel reports (real vim pane + fake-tmux argv pin)
//   - mouse_any_flag=0 → nothing reaches tmux: no copy-mode, no send-keys -X,
//     no -H raw bytes; the mode stays as it was (fake-tmux argv pin, real sh,
//     real sh already in desk copy mode)
//   - mouse_any_flag=1 and pane_in_mode=1 (copy mode entered at the desk over a
//     mouse-tracking program) → nothing reaches tmux; tmux would leave copy
//     mode on the raw bytes, so sending them would change the pane's mode
//   - PaneInMode / ExitCopyMode: the mode read and exit the input path uses to
//     leave a copy mode entered at the desk
//   - dead pane → ErrPaneNotFound

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// queryFlag is a helper to read a single tmux format variable from the pane.
func queryFlag(t *testing.T, tt *testTMUX, pane *Pane, format string) string {
	t.Helper()
	out, err := tt.run("display-message", "-p", "-t", pane.target, format)
	if err != nil {
		t.Fatalf("display-message %q: %v", format, err)
	}
	return strings.TrimSpace(out)
}

// waitForPane waits until the pane's running program has settled (brief sleep
// so e.g. vim has time to draw its screen and set mouse flags).
func waitForPane(d time.Duration) { time.Sleep(d) }

// historyShell is a pane command that prints 100 numbered rows (so copy mode
// has history to move through) and then stays an interactive sh with no mouse
// tracking.
const historyShell = `sh -c 'i=0; while [ $i -lt 100 ]; do echo HROW$i; i=$((i+1)); done; exec sh'`

// waitForHistory waits until the pane's history holds the printed rows.
func waitForHistory(t *testing.T, tt *testTMUX, pane *Pane) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if n, err := strconv.Atoi(queryFlag(t, tt, pane, "#{history_size}")); err == nil && n >= 50 {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("pane history never filled")
}

// TestInjectScrollBareShellNeverEntersCopyMode is the real-tmux half of the
// plain-pane branch: a bare sh (mouse_any_flag=0) scrolled up or down stays out
// of copy mode, and no raw wheel bytes land on its command line.
func TestInjectScrollBareShellNeverEntersCopyMode(t *testing.T) {
	tt := newTestTMUX(t)
	pane := tt.newPane(t, "sh")
	ctx := context.Background()

	if queryFlag(t, tt, pane, "#{mouse_any_flag}") != "0" {
		t.Fatal("precondition: mouse_any_flag should be 0 for bare sh")
	}

	for _, delta := range []int32{-1, -3, 2} {
		_ = pane.InjectScroll(ctx, delta) // reply vs. silent drop is not ruled; only the pane state is
		if got := queryFlag(t, tt, pane, "#{pane_in_mode}"); got != "0" {
			t.Fatalf("delta=%d: pane_in_mode = %q, want 0 (a scroll must never enter copy mode)", delta, got)
		}
	}
	screen, err := tt.run("capture-pane", "-p", "-t", pane.target)
	if err != nil {
		t.Fatalf("capture-pane: %v", err)
	}
	if strings.Contains(screen, ";1;1M") {
		t.Fatalf("raw wheel bytes reached a pane without mouse tracking: %q", screen)
	}
}

// TestInjectScrollLeavesDeskCopyModeUntouched covers a plain pane that was put
// into copy mode at the desk: a phone scroll neither leaves that mode nor moves
// tmux's copy-mode viewport.
func TestInjectScrollLeavesDeskCopyModeUntouched(t *testing.T) {
	tt := newTestTMUX(t)
	pane := tt.newPane(t, historyShell)
	ctx := context.Background()
	waitForHistory(t, tt, pane)

	if _, err := tt.run("copy-mode", "-t", pane.target); err != nil {
		t.Fatalf("enter copy-mode: %v", err)
	}
	if _, err := tt.run("send-keys", "-X", "-N", "5", "-t", pane.target, "scroll-up"); err != nil {
		t.Fatalf("position copy-mode history: %v", err)
	}
	before := queryFlag(t, tt, pane, "#{pane_in_mode} #{scroll_position}")
	if !strings.HasPrefix(before, "1 ") || before == "1 0" {
		t.Fatalf("precondition: want copy mode with a non-zero scroll position, got %q", before)
	}

	for _, delta := range []int32{-1, 3} {
		_ = pane.InjectScroll(ctx, delta)
		if got := queryFlag(t, tt, pane, "#{pane_in_mode} #{scroll_position}"); got != before {
			t.Fatalf("delta=%d: mode/scroll position = %q, want unchanged %q", delta, got, before)
		}
	}
}

// TestInjectScrollMouseTrackingNeverEntersCopyMode verifies that when
// mouse_any_flag=1 (app has mouse tracking, e.g. vim with mouse=a or Claude
// Code), InjectScroll takes the raw-byte path and never enters copy-mode.
// This is the real-pane behavioral half of the mouse_any_flag=1 assertion;
// TestInjectScrollArgvExactShapeMouseTrackingOn (below) pins the exact SGR
// hex bytes dispatched.
//
// vim itself does not visibly react to the injected bytes (less/vim do not
// respond to synthesised SGR bytes). That is unrelated to what this test
// checks: whether *our code* reaches for copy-mode when mouse tracking is on.
func TestInjectScrollMouseTrackingNeverEntersCopyMode(t *testing.T) {
	tt := newTestTMUX(t)
	// vim with set mouse=a: mouse_any_flag=1
	pane := tt.newPane(t, "vim -c 'set mouse=a' /dev/null")
	ctx := context.Background()

	waitForPane(1500 * time.Millisecond) // let vim draw and set mouse mode

	flag := queryFlag(t, tt, pane, "#{mouse_any_flag}")
	if flag != "1" {
		t.Skipf("vim+mouse did not enable mouse tracking (flag=%q); skipping", flag)
	}

	if err := pane.InjectScroll(ctx, -1); err != nil { // scroll up
		t.Fatalf("InjectScroll (mouse tracking): %v", err)
	}
	if queryFlag(t, tt, pane, "#{pane_in_mode}") != "0" {
		t.Error("pane_in_mode should stay 0: copy-mode must never be entered when mouse_any_flag=1")
	}
}

// TestInjectScrollMouseAppInDeskCopyModeStaysInMode is the real-tmux probe of
// the mouse_any_flag=1 + pane_in_mode=1 state: copy mode entered at the desk
// over a mouse-tracking program. Raw SGR bytes would make tmux leave copy mode,
// so a phone scroll must leave the pane in mode 1.
func TestInjectScrollMouseAppInDeskCopyModeStaysInMode(t *testing.T) {
	tt := newTestTMUX(t)
	pane := tt.newPane(t, "vim -c 'set mouse=a' /dev/null")
	ctx := context.Background()

	waitForPane(1500 * time.Millisecond)
	if flag := queryFlag(t, tt, pane, "#{mouse_any_flag}"); flag != "1" {
		t.Skipf("vim+mouse did not enable mouse tracking (flag=%q); skipping", flag)
	}
	if _, err := tt.run("copy-mode", "-t", pane.target); err != nil {
		t.Fatalf("enter copy-mode: %v", err)
	}
	if got := queryFlag(t, tt, pane, "#{mouse_any_flag} #{pane_in_mode}"); got != "1 1" {
		t.Fatalf("precondition: mouse_any_flag/pane_in_mode = %q, want \"1 1\"", got)
	}

	for _, delta := range []int32{-2, 2} {
		_ = pane.InjectScroll(ctx, delta)
		if got := queryFlag(t, tt, pane, "#{pane_in_mode}"); got != "1" {
			t.Fatalf("delta=%d: pane_in_mode = %q, want 1 (a scroll must not change the pane's mode)", delta, got)
		}
	}
}

// fakeTmuxScrollScript writes a fake tmux that answers list-panes and
// display-message deterministically and records the actions tmux would carry
// out. In every format it is given, #{mouse_any_flag} is mouseFlag and
// #{pane_in_mode} is $FAKE_PANE_IN_MODE (default 0), plain or as the test of a
// #{?…,…,…} conditional, so combined reads are answered too; a format left with
// any other variable fails.
//
// Each action is appended to $ARGS_LOG as one line (socket flag stripped):
// copy-mode and send-keys succeed; `if-shell -F <format> <command>` is
// evaluated the way tmux does when it runs it — the command is carried out
// (and logged, tokenised) only when the format expands to a non-empty value
// other than 0 — so a guarded dispatch counts only if tmux would run it; any
// other command (capture-pane included) is logged and fails. Tests therefore
// assert on what tmux would actually do, whichever dispatch form is used.
func fakeTmuxScrollScript(t *testing.T, mouseFlag string) (script, logPath string) {
	t.Helper()
	dir := t.TempDir()
	logPath = filepath.Join(dir, "argv.log")
	script = filepath.Join(dir, "fake-tmux")
	body := `#!/bin/sh
MOUSE='@MOUSE@'
MODE="${FAKE_PANE_IN_MODE:-0}"
expand() {
  printf '%s' "$1" | sed \
    -e "s/#{mouse_any_flag}/$MOUSE/g" -e "s/#{pane_in_mode}/$MODE/g" \
    -e "s/#{?mouse_any_flag,/#{?$MOUSE,/g" -e "s/#{?pane_in_mode,/#{?$MODE,/g" \
    -e 's/#{?1,\([^,}]*\),[^,}]*}/\1/g' -e 's/#{?0,[^,}]*,\([^,}]*\)}/\1/g'
}
case "$3" in
  list-panes) echo "%0"; exit 0;;
  display-message)
    for a; do fmt="$a"; done
    out=$(expand "$fmt")
    case "$out" in *'#{'*) exit 1;; esac
    echo "$out"; exit 0;;
  if-shell)
    case " $* " in *" -F "*) ;; *) shift 2; echo "$@" >> "$ARGS_LOG"; exit 1;; esac
    cmd=; for a; do cond="$cmd"; cmd="$a"; done
    out=$(expand "$cond")
    case "$out" in *'#{'*) shift 2; echo "$@" >> "$ARGS_LOG"; exit 1;; esac
    if [ -n "$out" ] && [ "$out" != 0 ]; then
      eval "set -- $cmd"
      echo "$@" >> "$ARGS_LOG"
    fi
    exit 0;;
  copy-mode|send-keys) shift 2; echo "$@" >> "$ARGS_LOG"; exit 0;;
  *) shift 2; echo "$@" >> "$ARGS_LOG"; exit 1;;
esac
`
	body = strings.ReplaceAll(body, "@MOUSE@", mouseFlag)
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatalf("write fake tmux: %v", err)
	}
	return script, logPath
}

// useFakeTmux points the package at script for the rest of the test.
func useFakeTmux(t *testing.T, script, logPath string) {
	t.Helper()
	old := tmuxBin
	tmuxBin = script
	t.Cleanup(func() { tmuxBin = old })
	t.Setenv("ARGS_LOG", logPath)
}

// readArgvLog returns the logged tmux calls, or nil when none were made.
func readArgvLog(t *testing.T, logPath string) []string {
	t.Helper()
	data, err := os.ReadFile(logPath)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatalf("read argv log: %v", err)
	}
	if s := strings.TrimSpace(string(data)); s != "" {
		return strings.Split(s, "\n")
	}
	return nil
}

// sgrWheelHexLine builds the exact space-separated hex byte line InjectScroll
// must dispatch for one SGR-1006 wheel event, computed independently of the
// production fmt.Sprintf call so this test does not just mirror the
// implementation. button is 64 (up) or 65 (down); coordinate is fixed 1;1.
func sgrWheelHexLine(button int) string {
	// "\x1b[<%d;1;1M" — %d is always two ASCII digits (64 or 65).
	chars := []byte{0x1b, '[', '<',
		byte('0' + button/10), byte('0' + button%10),
		';', '1', ';', '1', 'M'}
	hex := make([]string, len(chars))
	for i, c := range chars {
		hex[i] = fmt.Sprintf("%02x", c)
	}
	return strings.Join(hex, " ")
}

// TestInjectScrollArgvExactShapeMouseTrackingOn pins the exact tmux argv for
// the mouse_any_flag=1 path: one send-keys -H call carrying count SGR wheel
// events back to back, and confirms copy-mode is never invoked.
func TestInjectScrollArgvExactShapeMouseTrackingOn(t *testing.T) {
	script, logPath := fakeTmuxScrollScript(t, "1")
	useFakeTmux(t, script, logPath)

	p := NewPane("/sock/x", "%0")
	if err := p.InjectScroll(context.Background(), 2); err != nil { // scroll down x2
		t.Fatalf("InjectScroll: %v", err)
	}

	one := sgrWheelHexLine(65) // down
	want := "send-keys -H -t %0 " + one + " " + one
	if got := readArgvLog(t, logPath); len(got) != 1 || got[0] != want {
		t.Errorf("tmux calls = %q, want exactly [%q]", got, want)
	}
}

// TestInjectScrollArgvPlainPaneSendsNothing pins the mouse_any_flag=0 path:
// whatever the direction and whether or not the pane is already in a mode,
// no tmux action is issued — no copy-mode, no send-keys -X (scrolling tmux's
// own viewport) and no -H raw bytes (which would land on a bare shell's
// command line as garbage).
func TestInjectScrollArgvPlainPaneSendsNothing(t *testing.T) {
	for _, tc := range []struct {
		name   string
		inMode string
		delta  int32
	}{
		{"up", "0", -3},
		{"down", "0", 3},
		{"up_in_desk_copy_mode", "1", -3},
		{"down_in_desk_copy_mode", "1", 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			script, logPath := fakeTmuxScrollScript(t, "0")
			useFakeTmux(t, script, logPath)
			t.Setenv("FAKE_PANE_IN_MODE", tc.inMode)

			p := NewPane("/sock/x", "%0")
			_ = p.InjectScroll(context.Background(), tc.delta) // reply vs. silent drop is not ruled
			if got := readArgvLog(t, logPath); len(got) != 0 {
				t.Fatalf("plain pane (pane_in_mode=%s, delta=%d) must send nothing to tmux, got %q", tc.inMode, tc.delta, got)
			}
		})
	}
}

// TestInjectScrollArgvMouseAppInDeskCopyModeSendsNothing pins the
// mouse_any_flag=1 + pane_in_mode=1 state: raw SGR bytes would make tmux leave
// the desk's copy mode, so nothing is sent.
func TestInjectScrollArgvMouseAppInDeskCopyModeSendsNothing(t *testing.T) {
	for _, delta := range []int32{-2, 2} {
		script, logPath := fakeTmuxScrollScript(t, "1")
		useFakeTmux(t, script, logPath)
		t.Setenv("FAKE_PANE_IN_MODE", "1")

		p := NewPane("/sock/x", "%0")
		_ = p.InjectScroll(context.Background(), delta)
		if got := readArgvLog(t, logPath); len(got) != 0 {
			t.Fatalf("mouse app in desk copy mode (delta=%d) must send nothing to tmux, got %q", delta, got)
		}
	}
}

// TestPaneInMode verifies PaneInMode reports correctly for both states.
func TestPaneInMode(t *testing.T) {
	tt := newTestTMUX(t)
	pane := tt.newPane(t, "sh")
	ctx := context.Background()

	inMode, err := pane.PaneInMode(ctx)
	if err != nil {
		t.Fatalf("PaneInMode (normal): %v", err)
	}
	if inMode {
		t.Error("PaneInMode should be false for normal shell")
	}

	if _, err := tt.run("copy-mode", "-e", "-t", pane.target); err != nil {
		t.Fatalf("enter copy-mode: %v", err)
	}

	inMode, err = pane.PaneInMode(ctx)
	if err != nil {
		t.Fatalf("PaneInMode (copy-mode): %v", err)
	}
	if !inMode {
		t.Error("PaneInMode should be true after entering copy-mode")
	}
}

// TestExitCopyMode verifies ExitCopyMode transitions pane_in_mode from 1 to 0.
func TestExitCopyMode(t *testing.T) {
	tt := newTestTMUX(t)
	pane := tt.newPane(t, "sh")
	ctx := context.Background()

	if _, err := tt.run("copy-mode", "-e", "-t", pane.target); err != nil {
		t.Fatalf("enter copy-mode: %v", err)
	}
	if queryFlag(t, tt, pane, "#{pane_in_mode}") != "1" {
		t.Fatal("precondition: pane_in_mode should be 1")
	}

	if err := pane.ExitCopyMode(ctx); err != nil {
		t.Fatalf("ExitCopyMode: %v", err)
	}

	if queryFlag(t, tt, pane, "#{pane_in_mode}") != "0" {
		t.Error("pane_in_mode should be 0 after ExitCopyMode")
	}
}

// TestInjectScrollDeadPane verifies InjectScroll returns ErrPaneNotFound on a
// dead pane (requirePane fires before any tmux action).
func TestInjectScrollDeadPane(t *testing.T) {
	tt := newTestTMUX(t)
	dead := tt.deadPane(t)
	ctx := context.Background()

	err := dead.InjectScroll(ctx, -1)
	if !isErrPaneNotFound(err) {
		t.Errorf("expected ErrPaneNotFound, got %v", err)
	}
}

// isErrPaneNotFound reports whether err is or wraps ErrPaneNotFound.
func isErrPaneNotFound(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(err.Error(), ErrPaneNotFound.Error()) ||
		err == ErrPaneNotFound
}
