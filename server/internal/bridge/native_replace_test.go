package bridge

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestReplacementStateRequiresExactDeadRoot(t *testing.T) {
	p := NewPane("unused", "%3")
	proc := NativeProcess{PID: 53, RootPID: 53}
	for _, tc := range []struct {
		state string
		ok    bool
	}{
		{"%3||1|pi", true},
		{"%3|53|1|pi", true},
		{"%3|53|0|sh", true},
		{"%4||1|pi", false},
		{"%3||0|sh", false},
		{"%3|44|1|pi", false},
		{"%3|53||", false},
	} {
		if _, _, ok := p.replacementState([]byte(tc.state), proc); ok != tc.ok {
			t.Errorf("%q accepted=%v", tc.state, ok)
		}
	}
	proc.PID++
	if _, _, ok := p.replacementState([]byte("%3||1|pi"), proc); ok {
		t.Fatal("missing PID admitted for a non-root agent")
	}
}

func TestReplaceNativeAgentRootRealTmux(t *testing.T) {
	tmux, err := exec.LookPath("tmux")
	if err != nil {
		t.Skip("tmux unavailable")
	}
	sleep, err := exec.LookPath("sleep")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("TMUX", "")
	for _, name := range []string{"respawn", "recover", "timeout"} {
		t.Run(name, func(t *testing.T) {
			dir, err := os.MkdirTemp("", "pirt")
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { os.RemoveAll(dir) })
			socket, agent := filepath.Join(dir, "s"), filepath.Join(dir, "pi")
			if err := os.Symlink(sleep, agent); err != nil {
				t.Fatal(err)
			}
			run := func(args ...string) string {
				t.Helper()
				out, err := exec.Command(tmux, append([]string{"-f", "/dev/null", "-S", socket}, args...)...).CombinedOutput()
				if err != nil {
					t.Fatalf("%s: %v: %s", args[0], err, out)
				}
				return strings.TrimSpace(string(out))
			}
			t.Cleanup(func() { exec.Command(tmux, "-S", socket, "kill-server").Run() })
			id := run("new-session", "-d", "-P", "-F", "#{pane_id}", agent, "300")
			p := NewPane(socket, id)
			before := run("display-message", "-p", "-t", id, "#{remain-on-exit}")
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			proc, err := p.NativeAgent(ctx)
			if err != nil || proc.PID != proc.RootPID {
				t.Fatalf("not a verified root: %+v %v", proc, err)
			}
			args := []string{sleep, "120"}
			switch name {
			case "timeout":
				// Stall only the requested respawn (-c), not the recovery shell.
				shim := "#!/bin/sh\nif [ \"$3\" = respawn-pane ] && [ \"$6\" = -c ]; then exec sleep 10; fi\nexec \"$REAL_TMUX\" \"$@\"\n"
				if err := os.WriteFile(filepath.Join(dir, "tmux"), []byte(shim), 0700); err != nil {
					t.Fatal(err)
				}
				t.Setenv("REAL_TMUX", tmux)
				t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
				p.timeout = time.Second
			case "recover":
				// exec rejects NUL before tmux can respawn, after the stop.
				args = []string{"bad\x00command"}
			}
			err = p.ReplaceNativeAgent(ctx, proc, dir, args)
			if (err != nil) != (name != "respawn") || name == "timeout" && err != ErrTmuxTimeout {
				t.Fatalf("replace: %v", err)
			}
			state := run("display-message", "-p", "-t", id, "#{pane_id}|#{pane_pid}|#{pane_dead}|#{remain-on-exit}")
			parts := strings.Split(state, "|")
			if len(parts) != 4 || parts[0] != id || parts[1] == "" || parts[2] != "0" || parts[3] != before {
				t.Fatalf("lost pane or changed policy: %s", state)
			}
			if _, _, ok := p.replacementState([]byte(state), proc); ok {
				t.Fatalf("root process was not replaced: %s", state)
			}
		})
	}
}
