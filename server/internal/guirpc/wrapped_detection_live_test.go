package guirpc

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/agentmirror/agentmirror/internal/bridge"
	"github.com/agentmirror/agentmirror/internal/discovery"
)

// A launcher that runs Pi without exec (team-agent's `bash -c`) leads the
// foreground group, so tmux names the pane "bash". The pane is still a
// convertible terminal Pi; an idle wrapper beside it is not.
func TestWrappedTerminalPiIsDetectedBehindItsLauncher(t *testing.T) {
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
	sock := filepath.Join(root, "wr.sock")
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
	// A command after pi keeps bash from exec-ing it: bash stays the group leader.
	run("new-session", "-d", "-s", "wrapped", "-x", "120", "-y", "40", "-c", work, "-e", "PI_CODING_AGENT_DIR="+agent,
		"bash", "-c", "pi --no-session --no-extensions --no-skills; sleep 300")
	t.Cleanup(func() { exec.Command("tmux", "-S", sock, "kill-server").Run() })
	if got := run("list-sessions", "-F", "#{session_name}"); got != "wrapped" {
		t.Fatalf("not on the private socket: %s", got)
	}
	idle := run("split-window", "-d", "-P", "-F", "#{pane_id}", "-t", "wrapped", "-c", work, "bash", "-c", "sleep 300; true")
	paneOf := func(id string) discovery.Pane {
		fields := strings.Split(run("display-message", "-p", "-t", id, "#{pane_current_command}|#{pane_pid}"), "|")
		pid, _ := strconv.Atoi(fields[1])
		return discovery.Pane{Socket: sock, PaneID: id, CWD: work, Command: fields[0], PanePID: pid}
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	manager := NewManager()
	defer manager.Close()
	wrapped := run("list-panes", "-t", "wrapped", "-F", "#{pane_id}")
	wrapped = strings.Fields(wrapped)[0]
	var provider, mode string
	var pane discovery.Pane
	for until := time.Now().Add(30 * time.Second); time.Now().Before(until); time.Sleep(200 * time.Millisecond) {
		pane = paneOf(wrapped)
		if provider, mode = manager.DetectMode(ctx, pane); provider != "" {
			break
		}
	}
	if pane.Command != "bash" || provider != "pi" || mode != ModeTUI {
		t.Fatalf("wrapped terminal Pi: pane_current_command=%q detection=%q %q", pane.Command, provider, mode)
	}
	if provider, _ := manager.DetectMode(ctx, paneOf(idle)); provider != "" {
		t.Fatalf("an idle wrapper is not an agent: %q", provider)
	}
	process, err := bridge.NewPane(sock, wrapped).NativeAgent(ctx)
	if err != nil {
		t.Fatal(err)
	}
	// An unchanged pane keeps its verdict without spawning tmux or ps.
	bin := t.TempDir()
	calls := filepath.Join(bin, "calls")
	for _, name := range []string{"tmux", "ps"} {
		real, err := exec.LookPath(name)
		if err != nil {
			t.Fatal(err)
		}
		script := fmt.Sprintf("#!/bin/sh\nprintf '%%s\\n' '%s' >> '%s'\nexec '%s' \"$@\"\n", name, calls, real)
		if err := os.WriteFile(filepath.Join(bin, name), []byte(script), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	for i := 0; i < 5; i++ {
		if provider, mode := manager.DetectMode(ctx, pane); provider != "pi" || mode != ModeTUI {
			t.Fatalf("unchanged wrapped Pi lookup %d = %q %q", i, provider, mode)
		}
	}
	if spawned, _ := os.ReadFile(calls); len(spawned) != 0 {
		t.Fatalf("unchanged pane spawned %q", spawned)
	}
	// The agent leaving changes the group: even past the command gate the verdict is not reused.
	if err := syscall.Kill(process.PID, syscall.SIGKILL); err != nil {
		t.Fatal(err)
	}
	pane.Command = "node"
	for until := time.Now().Add(10 * time.Second); time.Now().Before(until); time.Sleep(100 * time.Millisecond) {
		if provider, _ = manager.DetectMode(ctx, pane); provider == "" {
			return
		}
	}
	t.Fatalf("exited wrapped Pi still detected as %q", provider)
}

func TestDetectionVerdictIsReusedOnlyForTheSameForegroundGroup(t *testing.T) {
	m := NewManager()
	defer m.Close()
	m.rememberDetection("r", "", "pi", ModeTUI)
	if _, ok := m.recallDetection("r", ""); ok {
		t.Fatal("an unreadable group cannot recall a verdict")
	}
	m.rememberDetection("r", "group-1", "pi", ModeTUI)
	if v, ok := m.recallDetection("r", "group-1"); !ok || v.provider != "pi" || v.mode != ModeTUI {
		t.Fatalf("same group = %+v %v", v, ok)
	}
	if _, ok := m.recallDetection("r", "group-2"); ok {
		t.Fatal("a changed group reused the old verdict")
	}
	m.mu.Lock()
	v := m.verdicts["r"]
	v.at = time.Now().Add(-detectionVerdictTTL)
	m.verdicts["r"] = v
	m.mu.Unlock()
	if _, ok := m.recallDetection("r", "group-1"); ok {
		t.Fatal("an expired verdict was reused")
	}
}
