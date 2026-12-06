package api

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/agentmirror/agentmirror/internal/protocol"
)

func TestScrollbackBudgetKeepsWholeRows(t *testing.T) {
	a, b := strings.Repeat("a", 524287), strings.Repeat("b", 524288)
	wide := strings.Repeat("w", 700000)
	for _, tc := range []struct {
		name       string
		rows, want []string
	}{
		{"one_byte_over", []string{a, b, ""}, []string{a, b}},
		{"exact_budget", []string{a, b}, []string{a, b}},
		{"boundary_inside_row", []string{wide, strings.Repeat("x", 400000)}, []string{wide}},
		{"oversize_first_row", []string{strings.Repeat("z", 1048577), "small"}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			write := func(name, data string, mode os.FileMode) {
				t.Helper()
				if err := os.WriteFile(filepath.Join(dir, name), []byte(data), mode); err != nil {
					t.Fatal(err)
				}
			}
			write("capture", strings.Join(tc.rows, "\n")+"\n", 0600)
			write("tmux", `#!/bin/sh
[ "$1" = "-S" ] && [ "$2" = "/perf14-synthetic-only" ] || exit 1
shift 2
echo "$*" >> "$PAGE_DIR/calls"
case "$1" in
display-message) echo "$PAGE_HISTORY 24";;
capture-pane) exec /bin/cat "$PAGE_DIR/capture";;
*) exit 1;;
esac
`, 0700)
			t.Setenv("PAGE_DIR", dir)
			t.Setenv("PAGE_HISTORY", strconv.Itoa(len(tc.rows)))
			t.Setenv("PATH", dir)
			start := -len(tc.rows)
			msg := perf14Request(t, 24, -100, uint32(len(tc.rows)))
			if msg.typ != wsBinary {
				f, err := protocol.UnmarshalFrame(msg.data)
				ef, ok := f.(protocol.ErrorFrame)
				if err != nil || !ok {
					t.Fatalf("unexpected reply %s: %v", msg.data, err)
				}
				if tc.want != nil {
					t.Fatalf("%s: got %s, want binary page", tc.name, ef.Code)
				}
				if ef.Code != protocol.ErrCodeInternal {
					t.Fatalf("oversize first row: got %s, want internal", ef.Code)
				}
			} else {
				if tc.want == nil {
					t.Fatal("oversize first row: got binary page, want internal")
				}
				perf14AssertReply(t, msg, int32(start), tc.want)
			}
			calls, err := os.ReadFile(filepath.Join(dir, "calls"))
			if err != nil {
				t.Fatal(err)
			}
			lines := strings.Split(strings.TrimSpace(string(calls)), "\n")
			if len(lines) != 2 || !strings.HasPrefix(lines[0], "display-message ") || !strings.Contains(lines[0], "#{history_size}") || !strings.Contains(lines[0], "#{pane_height}") || !strings.HasPrefix(lines[1], "capture-pane ") {
				t.Fatalf("want a single metadata query and capture, got %q", lines)
			}
			args := strings.Fields(lines[1])
			for flag, want := range map[string]string{"-S": fmt.Sprint(start), "-E": "-1"} {
				i := slices.Index(args, flag)
				if i < 0 || i+1 >= len(args) || args[i+1] != want {
					t.Fatalf("capture %s want %s: %q", flag, want, args)
				}
			}
		})
	}
}
