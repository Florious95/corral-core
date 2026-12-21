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

// Explicit opt-in, owned tmux/native Pi, no provider/model request.
func TestNativeIdentityRealPiGuard(t *testing.T) {
	root := os.Getenv("C2_NATIVE_ROOT")
	if root == "" {
		t.Skip("set C2_NATIVE_ROOT to an isolated project directory")
	}
	socket := filepath.Join(root, "n.sock")
	if !filepath.IsAbs(root) || len([]byte(socket)) >= 100 {
		t.Fatal("native fixture requires an absolute short isolated socket")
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
		cmd := exec.Command(tmux, append([]string{"-f", "/dev/null", "-S", socket}, args...)...)
		cmd.Env = append(os.Environ(), "TMUX=")
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("owned tmux %s: %v", args[0], err)
		}
		return strings.TrimSpace(string(out))
	}
	run("new-session", "-d", "-s", "c2-owned", "-c", root, "-e", "PI_CODING_AGENT_DIR="+filepath.Join(root, "agent"), pi, "--mode", "rpc", "--offline", "--no-session", "--no-extensions", "--no-skills", "--no-context-files", "--no-mcp")
	t.Cleanup(func() { exec.Command(tmux, "-S", socket, "kill-server").Run() })
	if run("list-sessions", "-F", "#{session_name}") != "c2-owned" {
		t.Fatal("owned socket self-check failed")
	}
	p := NewPane(socket, run("list-panes", "-F", "#{pane_id}"))
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	var proof *NativeIdentity
	initialized := false
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); {
		proof, _, err = p.NativeIdentityHint(ctx, nil)
		if err == nil && proof.Cacheable() {
			// Pi rewrites process.title during startup. A pre-rewrite fingerprint
			// correctly misses afterwards; hit assertions must cover mature Pi,
			// including literal-launch recovery of its erased RPC arguments.
			args, argvErr := processArguments(proof.process.PID)
			if argvErr == nil && len(args) > 0 && args[0] == "pi" && strings.Join(args[1:], "") == "" {
				proof, _, err = p.NativeIdentityHint(ctx, nil)
				initialized = err == nil && proof.Cacheable()
				if initialized {
					break
				}
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	if !initialized {
		t.Fatalf("initialized Pi must support scoped guard: err=%v cacheable=%v", err, proof.Cacheable())
	}
	if proof.process.Provider != "pi" || proof.process.Mode != "rpc" || proof.process.Args != nil || proof.process.Session != "" {
		t.Fatal("identity proof retained launch authority or has wrong capability")
	}
	for i := 0; i < 9; i++ {
		next, hit, err := p.NativeIdentityHint(ctx, proof)
		if err != nil || !hit || next != proof {
			t.Fatalf("current native identity failed hit guard at %d: hit=%v err=%v", i, hit, err)
		}
	}
	canceled, stop := context.WithCancel(ctx)
	stop()
	if _, _, err := p.NativeIdentityHint(canceled, proof); err == nil {
		t.Fatal("canceled identity returned proof")
	}
	run("kill-pane", "-t", p.target)
	if _, hit, err := p.NativeIdentityHint(ctx, proof); err == nil || hit {
		t.Fatal("exited pane reused old identity proof")
	}
}
