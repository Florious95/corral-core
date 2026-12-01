package bridge

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestInjectScrollRejectsOutOfRangeBeforeTmux(t *testing.T) {
	for _, d := range []int32{257, -257, -2147483648, 256, -256} {
		t.Run(fmt.Sprint(d), func(t *testing.T) {
			dir := t.TempDir()
			stub, trace := filepath.Join(dir, "tmux"), filepath.Join(dir, "calls")
			if err := os.WriteFile(stub, []byte("#!/bin/sh\necho called >> \"$ARGS_LOG\"\nexit 1\n"), 0700); err != nil {
				t.Fatal(err)
			}
			useFakeTmux(t, stub, trace)
			err := NewPane("/fixture", "%1").InjectScroll(context.Background(), d)
			calls := readArgvLog(t, trace)
			if d == 256 || d == -256 {
				if len(calls) == 0 {
					t.Fatalf("delta %d: legal boundary never reached tmux", d)
				}
				return
			}
			if len(calls) != 0 {
				t.Fatalf("delta %d: tmux invoked before range rejection", d)
			}
			if err == nil {
				t.Fatalf("delta %d: out-of-range wheel was accepted", d)
			}
		})
	}
}
