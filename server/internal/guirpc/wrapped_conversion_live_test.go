package guirpc

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/agentmirror/agentmirror/internal/bridge"
	"github.com/agentmirror/agentmirror/internal/discovery"
)

// Explicit live test: a Pi seat launched the way Team Agent launches one — a
// `sh -c` script that marks the pane, runs Pi with its full configuration, then
// parks the pane in an epilogue when Pi exits. Converting it must start the
// structured agent (not fall into the epilogue) and keep every option both ways.
func TestTeamAgentStyleSeatConvertsWithItsFullLaunch(t *testing.T) {
	root := os.Getenv("GUI_TUI_LIVE_ROOT")
	if root == "" {
		t.Skip("set GUI_TUI_LIVE_ROOT to a short project-local isolated directory")
	}
	if !filepath.IsAbs(root) {
		t.Fatal("live root must be absolute")
	}
	work, agent, sessions := filepath.Join(root, "work"), filepath.Join(root, "agent"), filepath.Join(root, "sessions")
	for _, dir := range []string{work, agent, sessions} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PI_CODING_AGENT_DIR", agent)
	sock := filepath.Join(root, "seat.sock")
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
	rules := `Seat rules; keep "quotes" and it's`
	// A flag only an extension knows: the daemon keeps it with its value, untouched.
	extension := filepath.Join(root, "seat-flag.ts")
	if err := os.WriteFile(extension, []byte(`export default function(pi) { pi.registerFlag("seat-role", {type: "string"}); }`), 0o600); err != nil {
		t.Fatal(err)
	}
	options := []string{"--offline", "--provider", "openai", "--model", "gpt-4.1", "--no-extensions", "--no-skills",
		"--extension", extension, "--seat-role", "developer",
		"--name", "seat", "--append-system-prompt", rules, "--session-dir", sessions}
	quoted := []string{"pi"}
	for _, option := range options {
		quoted = append(quoted, "'"+strings.ReplaceAll(option, "'", `'"'"'`)+"'")
	}
	script := `{ tmux -S "${TMUX%%,*}" set-option -p -t "$TMUX_PANE" @seat-status running >/dev/null 2>&1 || :; } && ` +
		strings.Join(quoted, " ") + `; rc=$?; tmux -S "${TMUX%%,*}" set-option -p -t "$TMUX_PANE" @seat-status "$rc" >/dev/null 2>&1; ` +
		`printf "[seat] pi exited with %s\n" "$rc"; trap '' INT QUIT; while :; do sleep 3600 & wait "$!"; done`
	run("new-session", "-d", "-s", "seat", "-x", "120", "-y", "40", "-c", work, "-e", "PI_CODING_AGENT_DIR="+agent, "/bin/sh", "-c", script)
	t.Cleanup(func() { exec.Command("tmux", "-S", sock, "kill-server").Run() })
	if got := run("list-sessions", "-F", "#{session_name}"); got != "seat" {
		t.Fatalf("not on the private socket: %s", got)
	}
	paneID := run("list-panes", "-F", "#{pane_id}")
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
		t.Fatalf("pane never reached %s: %v; screen:\n%s", mode, last, run("capture-pane", "-p", "-t", paneID))
		return bridge.NativeProcess{}
	}
	keeps := func(process bridge.NativeProcess, label string) {
		t.Helper()
		for i := 0; i+1 < len(options); i++ {
			if strings.HasPrefix(options[i], "--") && !strings.HasPrefix(options[i+1], "--") {
				at := slices.Index(process.Args, options[i])
				if at < 0 || at+1 >= len(process.Args) || process.Args[at+1] != options[i+1] {
					t.Fatalf("%s lost %s %q: argc=%d", label, options[i], options[i+1], len(process.Args))
				}
			}
		}
	}
	seat := waitMode(ModeTUI)
	keeps(seat, "seat launch")
	pane := discovery.Pane{Socket: sock, PaneID: paneID, CWD: work, Command: run("display-message", "-p", "-t", paneID, "#{pane_current_command}"), PanePID: seat.RootPID}
	manager := NewManager()
	defer manager.Close()
	if provider, mode := manager.DetectMode(ctx, pane); provider != "pi" || mode != ModeTUI {
		t.Fatalf("seat detection = %q %q", provider, mode)
	}
	data, err := manager.SwitchConversation(ctx, pane, ModeRPC, false)
	if err != nil && data["busy"] == true {
		data, err = manager.SwitchConversation(ctx, pane, ModeRPC, true)
	}
	if err != nil || data["mode"] != ModeRPC {
		t.Fatalf("to RPC: %v %v; screen:\n%s", data, err, run("capture-pane", "-p", "-t", paneID))
	}
	rpc := waitMode(ModeRPC)
	keeps(rpc, "structured agent")
	if rpc.RootPID == seat.RootPID {
		t.Fatal("the seat script was not re-run")
	}
	if status := run("display-message", "-p", "-t", paneID, "#{@seat-status}"); status != "running" {
		t.Fatalf("re-run seat script status = %q", status)
	}
	s, err := manager.sessionFor(ctx, pane)
	if err != nil {
		t.Fatal(err)
	}
	s.w.mu.Lock()
	id, file := s.w.sessionID, s.w.sessionFile
	s.w.mu.Unlock()
	if id == "" {
		t.Fatal("structured agent reported no session")
	}
	if data, err = manager.SwitchConversation(ctx, pane, ModeTUI, false); err != nil || data["mode"] != ModeTUI {
		t.Fatalf("to TUI: %v %v", data, err)
	}
	tui := waitMode(ModeTUI)
	keeps(tui, "restored terminal")
	if tui.PID == rpc.PID || (tui.Session != id && tui.Session != file) || slices.Contains(tui.Args, "rpc") {
		t.Fatalf("TUI must resume the same session as a terminal: pid_changed=%v session_matches=%v", tui.PID != rpc.PID, tui.Session == id || tui.Session == file)
	}
}
