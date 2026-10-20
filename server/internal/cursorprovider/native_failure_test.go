package cursorprovider

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestNativeExitAndForeignPipeAreNotHiddenOrHijacked(t *testing.T) {
	for _, scenario := range []string{"exit", "foreign_pipe"} {
		t.Run(scenario, func(t *testing.T) {
			socket, private := nativeFixtureSocket(t)
			script := "#!/bin/sh\n[ \"$1\" = acp ] || exit 97\n"
			if scenario == "exit" {
				script += "IFS= read -r line\nprintf '%s\\n' \"$line\"\nexit 0\n"
			} else {
				script += "exec cat\n"
			}
			executable := filepath.Join(t.TempDir(), "fixture-agent")
			if err := os.WriteFile(executable, []byte(script), 0700); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			transport, err := NewTmuxTransport(ctx, TmuxOptions{Socket: socket, Session: "fixture", CWD: t.TempDir(), Executable: executable, PrivateRoot: private})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { transport.Close() })
			if scenario == "exit" {
				payload := []byte("fixture\n")
				if _, err := transport.Write(payload); err != nil {
					t.Fatal(err)
				}
				got := make([]byte, len(payload))
				if _, err := io.ReadFull(transport, got); err != nil || string(got) != string(payload) {
					t.Fatal("native final bytes lost")
				}
			} else {
				foreign := filepath.Join(private, "foreign.txt")
				if _, err := tmuxRun(ctx, socket, "pipe-pane", "-O", "-t", transport.Pane(), "cat >"+shellQuote(foreign)); err != nil {
					t.Fatal(err)
				}
			}
			lost := make(chan error, 1)
			go func() { _, err := transport.Read(make([]byte, 1)); lost <- err }()
			select {
			case err := <-lost:
				if err == nil {
					t.Fatal("native loss hidden")
				}
			case <-ctx.Done():
				state, _ := tmuxRun(context.Background(), socket, "list-panes", "-a", "-F", "#{pane_id}|#{pane_dead}|#{pane_pid}|#{pane_current_command}|#{pane_pipe}")
				t.Fatalf("native EOF did not unblock stdout; owned fixture state: %s", state)
			}
			if err := transport.Close(); err != nil {
				t.Fatal(err)
			}
			if scenario == "foreign_pipe" {
				piped, err := tmuxRun(ctx, socket, "display-message", "-p", "-t", transport.Pane(), "#{pane_pipe}")
				if err != nil || strings.TrimSpace(piped) != "1" {
					t.Fatal("cleanup detached a foreign replacement pipe")
				}
			}
		})
	}
}
