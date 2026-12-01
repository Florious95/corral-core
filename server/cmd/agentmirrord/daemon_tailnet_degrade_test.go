package main

// daemon_tailnet_degrade_test.go: the daemon-level witness for "the tailnet
// never ends the process" (ruling 2026-11-30: when the tailnet fails, the
// daemon degrades to local listening instead of exiting).
//
// run() is driven in-process with a TS key configured and a tailnet node whose
// start is made to fail offline: the node's state file path is a directory, so
// the embedded node cannot open its state store and gives up before any
// network or control-plane contact (TS_CONTROL_URL also points at a closed
// local port as a second guard). tmux discovery is confined to an empty
// directory, so no real tmux server is contacted. The daemon announces itself
// once over DNS-SD on the local network while it runs; that is its normal,
// optional discovery aid and is withdrawn on shutdown.

import (
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// logFile is the stderr replacement the test polls.
type logFile string

func (l logFile) String() string {
	data, _ := os.ReadFile(string(l))
	return string(data)
}

// freeLoopbackPort returns a loopback port that was free a moment ago.
func freeLoopbackPort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("pick port: %v", err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()
	return port
}

// lanAnswers reports whether an HTTP request to the LAN listener gets any
// HTTP response (the status does not matter: any response proves it serves).
func lanAnswers(url string) bool {
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return false
	}
	_ = resp.Body.Close()
	return true
}

func TestRunTailnetStartFailureKeepsLANServing(t *testing.T) {
	const key = "tskey-test-degrade-never-sent"
	t.Setenv("TS_AUTHKEY", key)
	t.Setenv("TS_CONTROL_URL", "http://127.0.0.1:9")
	t.Setenv("TS_DEBUG_REGISTER", "")
	t.Setenv("AGENTMIRROR_E2E_DISCOVERY_SOCKET_DIRS", t.TempDir())

	// A short state root keeps the notification socket path under the AF_UNIX
	// limit.
	stateDir, err := os.MkdirTemp("", "amd")
	if err != nil {
		t.Fatalf("MkdirTemp: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(stateDir) })
	if err := os.MkdirAll(filepath.Join(stateDir, "tsnet", "tailscaled.state"), 0o700); err != nil {
		t.Fatalf("plant state-store blocker: %v", err)
	}

	// Capture the daemon's log (stderr) and silence its pairing print (stdout).
	logs := logFile(filepath.Join(t.TempDir(), "stderr.log"))
	stderr, err := os.Create(string(logs))
	if err != nil {
		t.Fatal(err)
	}
	devnull, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	oldStderr, oldStdout := os.Stderr, os.Stdout
	os.Stderr, os.Stdout = stderr, devnull
	t.Cleanup(func() {
		os.Stderr, os.Stdout = oldStderr, oldStdout
		_ = stderr.Close()
		_ = devnull.Close()
	})

	port := freeLoopbackPort(t)
	url := "http://127.0.0.1:" + strconv.Itoa(port) + "/"
	done := make(chan int, 1)
	go func() {
		done <- run([]string{
			"-listen", "127.0.0.1:" + strconv.Itoa(port),
			"-state-dir", stateDir,
			"-upload-dir", t.TempDir(),
			"-token", "pairing-test",
		})
	}()
	exited := func() (int, bool) {
		select {
		case code := <-done:
			return code, true
		default:
			return 0, false
		}
	}

	// The LAN listener serves.
	deadline := time.Now().Add(15 * time.Second)
	for !lanAnswers(url) {
		if code, ok := exited(); ok {
			t.Fatalf("daemon exited with %d before serving the LAN\n%s", code, logs)
		}
		if time.Now().After(deadline) {
			t.Fatalf("LAN listener never answered\n%s", logs)
		}
		time.Sleep(50 * time.Millisecond)
	}

	// The tailnet start fails and is logged as one credential-free warning.
	deadline = time.Now().Add(30 * time.Second)
	for !strings.Contains(logs.String(), "code=tailnet_up_failed") {
		if code, ok := exited(); ok {
			t.Fatalf("daemon exited with %d on a tailnet failure; it must degrade to LAN\n%s", code, logs)
		}
		if time.Now().After(deadline) {
			t.Fatalf("no tailnet_up_failed warning\n%s", logs)
		}
		time.Sleep(50 * time.Millisecond)
	}

	// The process keeps running and the LAN keeps serving after the failure.
	time.Sleep(500 * time.Millisecond)
	if code, ok := exited(); ok {
		t.Fatalf("daemon exited with %d after the tailnet failure; it must keep serving the LAN\n%s", code, logs)
	}
	if !lanAnswers(url) {
		t.Fatalf("LAN listener stopped answering after the tailnet failure\n%s", logs)
	}
	text := logs.String()
	if n := strings.Count(text, "code=tailnet_up_failed"); n != 1 {
		t.Errorf("tailnet_up_failed warnings = %d, want 1\n%s", n, text)
	}
	if strings.Contains(text, key) {
		t.Errorf("daemon log leaks the TS key\n%s", text)
	}
	if !strings.Contains(text, "level=WARN") {
		t.Errorf("tailnet failure must be a warning\n%s", text)
	}

	// A normal stop still ends the daemon cleanly.
	if err := syscall.Kill(os.Getpid(), syscall.SIGTERM); err != nil {
		t.Fatalf("signal: %v", err)
	}
	select {
	case code := <-done:
		if code != 0 {
			t.Fatalf("exit code after SIGTERM = %d, want 0\n%s", code, logs)
		}
	case <-time.After(20 * time.Second):
		t.Fatalf("daemon did not stop after SIGTERM\n%s", logs)
	}
}
