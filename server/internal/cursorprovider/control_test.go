package cursorprovider

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNativeControlSharedPerSocketWithoutResizeOwnership(t *testing.T) {
	socket, private := nativeFixtureSocket(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	before, err := tmuxRun(ctx, socket, "display-message", "-p", "-t", "%0", "#{pane_width}x#{pane_height}")
	if err != nil {
		t.Fatal(err)
	}
	executable := filepath.Join(t.TempDir(), "fixture-agent")
	if err := os.WriteFile(executable, []byte("#!/bin/sh\n[ \"$1\" = acp ] || exit 97\nexec cat\n"), 0700); err != nil {
		t.Fatal(err)
	}
	opts := TmuxOptions{Socket: socket, Session: "fixture", CWD: t.TempDir(), Executable: executable, PrivateRoot: private}
	first, err := NewTmuxTransport(ctx, opts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { first.Close() })
	second, err := NewTmuxTransport(ctx, opts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { second.Close() })
	if first.commands != second.commands {
		t.Fatal("multiple persistent control clients for one socket")
	}
	after, err := tmuxRun(ctx, socket, "display-message", "-p", "-t", "%0", "#{pane_width}x#{pane_height}")
	if err != nil || after != before {
		t.Fatal("hidden control client changed existing pane geometry")
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-second.commands.done:
		t.Fatal("one binding close broke another")
	default:
	}
	got := make([]byte, 2)
	done := make(chan error, 1)
	go func() { _, err := io.ReadFull(second, got); done <- err }()
	if _, err := second.Write([]byte("x\n")); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if err != nil || string(got) != "x\n" {
			t.Fatal("shared control input corrupted")
		}
	case <-ctx.Done():
		t.Fatal("shared control stalled")
	}
	if err := second.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-second.commands.waited:
	default:
		t.Fatal("control child not reaped")
	}
	controlOwners.Lock()
	remaining := controlOwners.entries[socket]
	controlOwners.Unlock()
	if remaining != nil {
		t.Fatal("empty control registry entry retained")
	}
}
