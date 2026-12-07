package bridge

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestLiteralChunksPreserveBytesUTF8AndArgv(t *testing.T) {
	for _, mode := range []string{"text", "raw"} {
		for _, tc := range []struct{ name, text string }{
			{"short", "short中文"},
			{"near-limit", strings.Repeat("x", (1<<20)-1024)},
			{"unicode-boundary", strings.Repeat("x", literalChunkBytes-1) + strings.Repeat("中文🙂", 6000)},
		} {
			t.Run(mode+"/"+tc.name, func(t *testing.T) {
				text := tc.text
				dir := t.TempDir()
				argsLog, checksLog := filepath.Join(dir, "args"), filepath.Join(dir, "checks")
				script := filepath.Join(dir, "tmux")
				if err := os.WriteFile(script, []byte(`#!/bin/sh
case "$3" in
  list-panes) printf x >> "$CHECKS_LOG"; echo '%0';;
  send-keys) shift 2; printf '%s\000' "$@" >> "$ARGS_LOG";;
  *) exit 1;;
esac
`), 0o700); err != nil {
					t.Fatal(err)
				}
				old := tmuxBin
				tmuxBin = script
				t.Cleanup(func() { tmuxBin = old })
				t.Setenv("ARGS_LOG", argsLog)
				t.Setenv("CHECKS_LOG", checksLog)
				p := NewPane("/synthetic/socket", "%0")
				var err error
				if mode == "raw" {
					err = p.InjectRaw(context.Background(), []byte(text))
				} else {
					err = p.TypeKeys(context.Background(), text)
				}
				if err != nil {
					t.Fatalf("literal injection failed: %v", err)
				}
				data, err := os.ReadFile(argsLog)
				if err != nil {
					t.Fatal(err)
				}
				args := bytes.Split(bytes.TrimSuffix(data, []byte{0}), []byte{0})
				if len(args)%6 != 0 {
					t.Fatalf("unexpected send-keys argv framing: %d", len(args))
				}
				var received []byte
				for i := 0; i < len(args); i += 6 {
					prefix := bytes.Join(args[i:i+5], []byte{' '})
					if string(prefix) != "send-keys -t %0 -l --" {
						t.Fatalf("literal contract changed: %q", prefix)
					}
					chunk := args[i+5]
					if len(chunk) > literalChunkBytes || !utf8.Valid(chunk) {
						t.Fatalf("invalid chunk boundary: size=%d utf8=%v", len(chunk), utf8.Valid(chunk))
					}
					received = append(received, chunk...)
				}
				if string(received) != text {
					t.Fatal("literal byte order/content changed")
				}
				if len(text) <= literalChunkBytes && len(args) != 6 {
					t.Fatal("small input no longer uses its original single argv")
				}
				checks, err := os.ReadFile(checksLog)
				if err != nil || string(checks) != "x" {
					t.Fatalf("pane checked more than once: %q, %v", checks, err)
				}
			})
		}
	}
}
