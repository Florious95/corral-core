package guirpc

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/agentmirror/agentmirror/internal/bridge"
	"github.com/agentmirror/agentmirror/internal/discovery"
)

// Explicit live test: official Pi typed into a shell in a private tmux, no cloud
// call. Pi erases its own argv, the pane's start command is the shell, and the
// daemon has never bridged it: the hardest case for TUI -> GUI -> TUI -> GUI.
func TestTerminalPiTypedInShellConvertsBothWays(t *testing.T) {
	root := os.Getenv("GUI_TUI_LIVE_ROOT")
	if root == "" {
		t.Skip("set GUI_TUI_LIVE_ROOT to a short project-local isolated directory")
	}
	if !filepath.IsAbs(root) {
		t.Fatal("live root must be absolute")
	}
	work, agent := filepath.Join(root, "work"), filepath.Join(root, "agent")
	for _, dir := range []string{work, agent} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	// Pi and the daemon resolve the same isolated store; the user's real store is never touched.
	t.Setenv("PI_CODING_AGENT_DIR", agent)
	sock := filepath.Join(root, "gt.sock")
	if len(sock) >= 100 {
		t.Fatal("socket path is too long")
	}
	run := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("tmux", append([]string{"-S", sock}, args...)...)
		cmd.Env = append(os.Environ(), "TMUX=")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("tmux %s: %v %s", args[0], err, out)
		}
		return strings.TrimSpace(string(out))
	}
	run("new-session", "-d", "-s", "gui-tui", "-x", "120", "-y", "40", "-c", work, "-e", "PI_CODING_AGENT_DIR="+agent, "/bin/sh")
	t.Cleanup(func() { exec.Command("tmux", "-S", sock, "kill-server").Run() })
	if got := run("list-sessions", "-F", "#{session_name}"); got != "gui-tui" {
		t.Fatalf("not on the private socket: %s", got)
	}
	paneID := run("list-panes", "-F", "#{pane_id}")
	run("send-keys", "-t", paneID, "-l", "pi --no-extensions --no-skills")
	run("send-keys", "-t", paneID, "Enter")
	p := bridge.NewPane(sock, paneID)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	waitMode := func(mode string) bridge.NativeProcess {
		t.Helper()
		var last error
		for until := time.Now().Add(30 * time.Second); time.Now().Before(until); time.Sleep(100 * time.Millisecond) {
			process, err := p.NativePi(ctx)
			if err == nil && process.Mode == mode {
				return process
			}
			last = err
		}
		t.Fatalf("pane never reached %s: %v", mode, last)
		return bridge.NativeProcess{}
	}
	typed := waitMode(ModeTUI)
	// Pi's process title may or may not erase its argv; both must convert.
	t.Logf("typed terminal Pi argv visible=%v argc=%d", len(typed.Args) > 1, len(typed.Args))
	pane := discovery.Pane{Socket: sock, PaneID: paneID, CWD: work, Command: "node"}
	if command := run("display-message", "-p", "-t", paneID, "#{pane_current_command}"); command != "" {
		pane.Command = command
	}
	manager := NewManager()
	defer manager.Close()
	if provider, mode := manager.DetectMode(ctx, pane); provider != "pi" || mode != ModeTUI {
		t.Fatalf("typed terminal Pi detection = %q %q", provider, mode)
	}
	if _, err := manager.OpenWindow(ctx, pane, strings.Repeat("a", 32)); !errors.Is(err, ErrTerminalMode) {
		t.Fatalf("terminal window = %v", err)
	}
	// Nothing written since launch: a new session. An invisible launch asks consent first.
	data, err := manager.SwitchConversation(ctx, pane, ModeRPC, false)
	if erased := len(typed.Args) == 1; erased != (err != nil && data["busy"] == true) {
		t.Fatalf("consent must be asked exactly when the launch is invisible: erased=%v result=%v %v", erased, data, err)
	}
	if err != nil {
		data, err = manager.SwitchConversation(ctx, pane, ModeRPC, true)
	}
	if err != nil || data["mode"] != ModeRPC {
		t.Fatalf("to RPC: %v %v", data, err)
	}
	rpc := waitMode(ModeRPC)
	if provider, mode := manager.DetectMode(ctx, pane); provider != "pi" || mode != ModeRPC {
		t.Fatalf("after conversion detection = %q %q", provider, mode)
	}
	s, err := manager.sessionFor(ctx, pane)
	if err != nil {
		t.Fatal(err)
	}
	s.w.mu.Lock()
	id := s.w.sessionID
	s.w.mu.Unlock()
	if id == "" {
		t.Fatal("structured agent reported no session")
	}
	if data, err = manager.SwitchConversation(ctx, pane, ModeTUI, false); err != nil || data["mode"] != ModeTUI {
		t.Fatalf("to TUI: %v %v", data, err)
	}
	tui := waitMode(ModeTUI)
	if tui.PID == rpc.PID || tui.Session != id {
		t.Fatalf("TUI must resume the same session: pid=%d session_matches=%v", tui.PID, tui.Session == id)
	}
	// A fresh bridge (daemon restart) must recover the identity from the launch record alone.
	manager.Close()
	manager = NewManager()
	if data, err = manager.SwitchConversation(ctx, pane, ModeRPC, false); err != nil || data["mode"] != ModeRPC {
		t.Fatalf("back to RPC after restart: %v %v", data, err)
	}
	waitMode(ModeRPC)
	s, err = manager.sessionFor(ctx, pane)
	if err != nil {
		t.Fatal(err)
	}
	s.w.mu.Lock()
	again := s.w.sessionID
	s.w.mu.Unlock()
	if again != id {
		t.Fatalf("session identity changed across conversions: %q -> %q", id, again)
	}
}
