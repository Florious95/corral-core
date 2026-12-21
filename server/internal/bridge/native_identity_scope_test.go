package bridge

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Owned tmux socket, a fake supported agent (a "pi"-named link to sleep) and
// a counting ps shim first on PATH. The display hint's full miss must reach
// the same unique-agent decision as the ps-based NativeAgent proof while
// starting zero ps processes; NativeAgent (the mutation proof) still runs ps.
func TestNativeIdentityHintMissUsesKernelScopeWithoutPS(t *testing.T) {
	tmux, err := exec.LookPath("tmux")
	if err != nil {
		t.Skip("tmux not installed")
	}
	realPS, err := exec.LookPath("ps")
	if err != nil {
		t.Skip("ps not installed")
	}
	sleep, err := exec.LookPath("sleep")
	if err != nil {
		t.Skip("sleep not installed")
	}
	dir, err := os.MkdirTemp("", "amh")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	socket := filepath.Join(dir, "s")
	agent := filepath.Join(dir, "pi")
	if err := os.Symlink(sleep, agent); err != nil {
		t.Fatal(err)
	}
	shim := filepath.Join(dir, "bin")
	counter := filepath.Join(dir, "ps-count")
	if err := os.MkdirAll(shim, 0o700); err != nil {
		t.Fatal(err)
	}
	script := "#!/bin/sh\necho x >> '" + counter + "'\nexec '" + realPS + "' \"$@\"\n"
	if err := os.WriteFile(filepath.Join(shim, "ps"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", shim+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("TMUX", "")
	run := func(args ...string) string {
		t.Helper()
		out, err := exec.Command(tmux, append([]string{"-f", "/dev/null", "-S", socket}, args...)...).Output()
		if err != nil {
			t.Fatalf("owned tmux %s: %v", args[0], err)
		}
		return strings.TrimSpace(string(out))
	}
	t.Cleanup(func() { exec.Command(tmux, "-S", socket, "kill-server").Run() })
	psCount := func() int {
		data, _ := os.ReadFile(counter)
		return strings.Count(string(data), "x")
	}
	cases := []struct {
		name, command string
		want          error
	}{
		{"unique", agent + " 300; true", nil},
		{"none", sleep + " 300; true", ErrNoNativeAgent},
		{"ambiguous", agent + " 300 & " + agent + " 301; true", ErrAmbiguousNativeAgent},
	}
	for i, tc := range cases {
		session := "hint" + string(rune('a'+i))
		if i == 0 {
			run("new-session", "-d", "-s", session, "sh", "-c", tc.command)
			if got := run("list-sessions", "-F", "#{session_name}"); got != session {
				t.Fatalf("owned socket self-check failed: %q", got)
			}
		} else {
			run("new-session", "-d", "-s", session, "sh", "-c", tc.command)
		}
		p := NewPane(socket, run("list-panes", "-t", session, "-F", "#{pane_id}"))
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		var proof *NativeIdentity
		var hintErr error
		// The shell forks the agent after the session starts; wait for it.
		for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
			before := psCount()
			proof, _, hintErr = p.NativeIdentityHint(ctx, nil)
			if psCount() != before {
				t.Fatalf("%s: display hint full miss started ps", tc.name)
			}
			if errors.Is(hintErr, tc.want) && (tc.want != nil || proof.Cacheable()) {
				break
			}
		}
		if !errors.Is(hintErr, tc.want) {
			t.Fatalf("%s: hint err=%v want %v", tc.name, hintErr, tc.want)
		}
		before := psCount()
		process, agentErr := p.NativeAgent(ctx)
		cancel()
		if psCount() == before {
			t.Fatalf("%s: mutation proof no longer runs its independent fresh probe", tc.name)
		}
		if !errors.Is(agentErr, tc.want) {
			t.Fatalf("%s: NativeAgent err=%v, hint err=%v", tc.name, agentErr, hintErr)
		}
		if tc.want != nil {
			continue
		}
		got := proof.Process()
		if !proof.Cacheable() || got.Args != nil || got.Session != "" {
			t.Fatalf("%s: hint retained launch authority or lost cacheability", tc.name)
		}
		if got.PID != process.PID || got.Started != process.Started || got.Group != process.Group || got.TTY != process.TTY || got.Provider != "pi" || got.Mode != "tui" || got.Provider != process.Provider || got.Mode != process.Mode {
			t.Fatalf("%s: hint %+v differs from fresh proof %+v", tc.name, got, process)
		}
		// A verified hit reuses the scoped guard, also without ps.
		before = psCount()
		ctx, cancel = context.WithTimeout(context.Background(), 10*time.Second)
		next, hit, err := p.NativeIdentityHint(ctx, proof)
		cancel()
		if err != nil || !hit || next != proof || psCount() != before {
			t.Fatalf("%s: hit guard hit=%v err=%v ps=%d", tc.name, hit, err, psCount()-before)
		}
	}
}
