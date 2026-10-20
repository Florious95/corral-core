package cursorprovider

import (
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"golang.org/x/term"
)

func nativeFixtureSocket(t *testing.T) (string, string) {
	t.Helper()
	if _, err := exec.LookPath("tmux"); err != nil {
		t.Fatal("tmux is required for native offline transport evidence")
	}
	dir, err := os.MkdirTemp("", "ct-")
	if err != nil {
		t.Fatal(err)
	}
	socket := filepath.Join(dir, "sock")
	env := []string{}
	for _, v := range os.Environ() {
		if !strings.HasPrefix(v, "TMUX=") && !strings.HasPrefix(v, "TMUX_TMPDIR=") {
			env = append(env, v)
		}
	}
	cmd := exec.Command("tmux", "-f", "/dev/null", "-S", socket, "new-session", "-d", "-s", "fixture", "sleep 300")
	cmd.Env = env
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("owned socket create: %v %s", err, out)
	}
	verified := exec.Command("tmux", "-S", socket, "display-message", "-p", "#{socket_path}")
	verified.Env = env
	if out, err := verified.Output(); err != nil || strings.TrimSpace(string(out)) != socket {
		t.Fatal("socket isolation self-check failed")
	}
	t.Cleanup(func() {
		cmd := exec.Command("tmux", "-S", socket, "kill-server")
		cmd.Env = env
		cmd.Run()
		os.RemoveAll(dir)
	})
	private, err := os.MkdirTemp(t.TempDir(), "private-")
	if err != nil {
		t.Fatal(err)
	}
	return socket, private
}
func TestNativeTmuxRawPipeNoEchoLongUTF8AndCleanup(t *testing.T) {
	socket, private := nativeFixtureSocket(t)
	executable := filepath.Join(t.TempDir(), "fixture-agent")
	if err := os.WriteFile(executable, []byte("#!/bin/sh\n[ \"$1\" = acp ] || exit 97\nprintf SYNTHETIC_STDERR_ONLY >&2\nexec cat\n"), 0700); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	transport, err := NewTmuxTransport(ctx, TmuxOptions{Socket: socket, Session: "fixture", CWD: t.TempDir(), Executable: executable, PrivateRoot: private})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { transport.Close() })
	ttyPath := transport.ttyPath
	original := transport.termState
	payload := []byte(`{"jsonrpc":"2.0","id":0,"method":"initialize","params":{"protocolVersion":1,"padding":"` + strings.Repeat("中文", 1600) + `"}}` + "\n")
	if len(payload) <= 9001 {
		t.Fatal("long fixture is not long")
	}
	got := make([]byte, len(payload))
	read := make(chan error, 1)
	go func() { _, err := io.ReadFull(transport, got); read <- err }()
	if n, err := transport.Write(payload); err != nil || n != len(payload) {
		t.Fatalf("write %d/%d: %v", n, len(payload), err)
	}
	select {
	case err := <-read:
		if err != nil {
			state, _ := tmuxRun(context.Background(), socket, "list-panes", "-a", "-F", "#{pane_id}|#{pane_pid}|#{pane_current_command}|#{pane_pipe}")
			capture, _ := tmuxRun(context.Background(), socket, "capture-pane", "-p", "-t", transport.Pane())
			t.Fatalf("raw read: %v stderr=%d native=%s owned fixture capture=%s", err, transport.StderrBytes(), state, preview(capture, 400))
		}
	case <-ctx.Done():
		t.Fatal("raw long input was truncated or stalled")
	}
	if !bytes.Equal(got, payload) {
		t.Fatal("echo/canonical/newline transformation corrupted raw bytes")
	}
	deadline := time.Now().Add(time.Second)
	for transport.StderrBytes() == 0 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if transport.StderrBytes() == 0 {
		t.Fatal("separate stderr was not drained")
	}
	log, err := os.ReadFile(filepath.Join(transport.dir, "stderr.log"))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(log, []byte("SYNTHETIC_STDERR_ONLY")) {
		t.Fatal("stderr content escaped the safe diagnostic filter")
	}
	if err := transport.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(transport.dir); !os.IsNotExist(err) {
		t.Fatal("private transport residue remains")
	}
	f, err := os.OpenFile(ttyPath, os.O_RDWR, 0)
	if err != nil {
		t.Fatal("native user pane was killed")
	}
	defer f.Close()
	restored, err := term.GetState(int(f.Fd()))
	if err != nil || !reflect.DeepEqual(restored, original) {
		t.Fatal("original termios was not restored")
	}
}
