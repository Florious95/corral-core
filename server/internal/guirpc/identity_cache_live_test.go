package guirpc

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/agentmirror/agentmirror/internal/bridge"
	"github.com/agentmirror/agentmirror/internal/discovery"
)

func TestDetectionRealPiCommandBudget(t *testing.T) {
	root := os.Getenv("C2_NATIVE_ROOT")
	if root == "" {
		t.Skip("set C2_NATIVE_ROOT to an isolated project directory")
	}
	socket := filepath.Join(root, "m.sock")
	if !filepath.IsAbs(root) || len([]byte(socket)) >= 100 {
		t.Fatal("owned fixture requires a short absolute socket")
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	pi, err := exec.LookPath("pi")
	if err != nil {
		t.Fatal(err)
	}
	tmux, err := exec.LookPath("tmux")
	if err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) string {
		t.Helper()
		cmd := exec.Command(tmux, append([]string{"-S", socket}, args...)...)
		cmd.Env = append(os.Environ(), "TMUX=")
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("owned tmux %s failed: %v", args[0], err)
		}
		return strings.TrimSpace(string(out))
	}
	run("new-session", "-d", "-s", "c2-cache-owned", "-c", root, pi, "--mode", "rpc", "--no-session", "--no-extensions", "--no-skills")
	t.Cleanup(func() { exec.Command(tmux, "-S", socket, "kill-server").Run() })
	if run("list-sessions", "-F", "#{session_name}") != "c2-cache-owned" {
		t.Fatal("tmux socket self-check failed")
	}
	pane := discovery.Pane{Socket: socket, PaneID: run("list-panes", "-F", "#{pane_id}"), Command: "pi", CWD: root, Session: "c2-cache-owned"}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	p := bridge.NewPane(socket, pane.PaneID)
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); {
		_, err = p.NativeAgent(ctx)
		if err == nil {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if err != nil {
		t.Fatalf("owned native readiness: %v", err)
	}
	// NativeAgent can identify node before Pi has installed its process
	// title. Measure the two paths against the same ready RPC process.
	run("send-keys", "-t", pane.PaneID, "-l", `{"id":"budget-ready","type":"get_state"}`)
	run("send-keys", "-t", pane.PaneID, "Enter")
	for !strings.Contains(run("capture-pane", "-p", "-J", "-t", pane.PaneID), `"command":"get_state"`) {
		if ctx.Err() != nil {
			t.Fatal("Pi RPC did not answer the readiness request")
		}
		time.Sleep(50 * time.Millisecond)
	}
	bin := t.TempDir()
	counts := filepath.Join(bin, "commands")
	for _, name := range []string{"tmux", "ps"} {
		real, err := exec.LookPath(name)
		if err != nil {
			t.Fatal(err)
		}
		// Record only command KIND, never argv/launch text or credentials.
		script := fmt.Sprintf("#!/bin/sh\nprintf '%%s\\n' '%s' >> '%s'\nexec '%s' \"$@\"\n", name, counts, real)
		if err := os.WriteFile(filepath.Join(bin, name), []byte(script), 0700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	for i := 0; i < 10; i++ {
		if _, err := p.NativeAgent(ctx); err != nil {
			t.Fatal(err)
		}
	}
	baseline, err := os.ReadFile(counts)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(counts, nil, 0600); err != nil {
		t.Fatal(err)
	}
	m := NewManager()
	defer m.Close()
	var born time.Time
	for i := 0; i < 10; i++ {
		generation, finish := m.BeginDetection(ctx)
		if got := m.Detect(generation, pane); got != "pi" {
			finish(false)
			t.Fatalf("native capability changed at lookup %d: %q", i, got)
		}
		finish(true)
		entry := m.identities[refOf(pane)]
		if entry == nil || !entry.committed || !entry.proof.Cacheable() {
			t.Fatal("accepted inventory did not cache complete native proof")
		}
		if i == 0 {
			born = entry.born
		} else if !entry.born.Equal(born) {
			t.Fatal("cache hit renewed full-probe age")
		}
	}
	candidate, err := os.ReadFile(counts)
	if err != nil {
		t.Fatal(err)
	}
	before, after := len(strings.Fields(string(baseline))), len(strings.Fields(string(candidate)))
	t.Logf("real 10-lookups: full_commands=%d cached_commands=%d cached_ps=%d age_ms=%d", before, after, strings.Count(string(candidate), "ps\n"), time.Since(born).Milliseconds())
	// The inventory miss now uses kernel scope, not the mutation-only ps probe.
	if after > 12 || strings.Count(string(candidate), "ps\n") != 0 || after*100 > before*40 || time.Since(born) >= identityTTL {
		t.Fatal("real lookup command budget or 5s fixture window failed")
	}
	m.Close()
	if len(m.identities) != 0 || len(m.identityFlights) != 0 || len(m.identitySlots) != 0 {
		t.Fatal("Close retained identity resources")
	}
}
