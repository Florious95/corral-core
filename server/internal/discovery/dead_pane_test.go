package discovery

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestBuildModelSkipsUnknownWorkspaceCWD(t *testing.T) {
	model := buildModel([]Pane{
		{Socket: "/tmp/test.sock", PaneID: "%0", CWD: ""},
		{Socket: "/tmp/test.sock", PaneID: "%1", CWD: "/repo"},
	})
	if len(model.Workspaces) != 1 || model.Workspaces[0].CWD != "/repo" ||
		len(model.Workspaces[0].Panes) != 1 || model.Workspaces[0].Panes[0].PaneID != "%1" {
		t.Fatalf("unknown cwd polluted workspace model: %+v", model)
	}
}

func TestScanServerSkipsDeadKeepalivePanes(t *testing.T) {
	tmp := testSocketRoot(t)
	cwd := mkdirTmp(t, tmp, "repo")
	socket := startTestServer(t, tmp, "srv-a", cwd, "-s", "live", "sleep 600")
	tmux := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("tmux", append([]string{"-S", socket}, args...)...)
		cmd.Env = append(envWithout(os.Environ(), "TMUX"), "TMUX_TMPDIR="+tmp)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("tmux %v: %v: %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	dead := tmux("new-window", "-d", "-P", "-F", "#{pane_id}", "-t", "live", "-n", "[team-agent keepalive]", "-c", cwd, "sleep 600")
	tmux("set-window-option", "-t", dead, "remain-on-exit", "on")
	tmux("respawn-pane", "-k", "-t", dead, "exit 0")
	deadline := time.Now().Add(3 * time.Second)
	for tmux("display-message", "-p", "-t", dead, "#{pane_dead}") != "1" {
		if time.Now().After(deadline) {
			t.Fatal("keepalive fixture never became a dead pane")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if got := tmux("display-message", "-p", "-t", dead, "#{pane_current_path}"); got != "" {
		t.Fatalf("dead fixture unexpectedly has a process cwd: %q", got)
	}
	// A saved cwd keeps a managed replacement pane attributable to its real
	// workspace, even while the worker has exited and is about to respawn.
	for i, saved := range []string{"", "/saved/repo"} {
		tmux("set-option", "-p", "-t", dead, "@corral_cwd", saved)
		panes, err := scanServer(context.Background(), socket, discardLogger())
		if err != nil {
			t.Fatal(err)
		}
		if len(panes) != 1+i {
			t.Fatalf("wrong pane count (saved cwd=%q): %+v", saved, panes)
		}
		foundDead := false
		for _, pane := range panes {
			if pane.CWD == "" {
				t.Fatalf("unknown cwd survived scan: %+v", pane)
			}
			if pane.PaneID == dead {
				foundDead = true
				if pane.CWD != saved {
					t.Fatalf("saved cwd lost: %+v", pane)
				}
			}
		}
		if foundDead != (saved != "") {
			t.Fatalf("replacement pane retention=%v for saved cwd %q", foundDead, saved)
		}
	}
}
