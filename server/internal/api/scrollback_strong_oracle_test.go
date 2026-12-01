package api

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/agentmirror/agentmirror/internal/protocol"
	"github.com/coder/websocket"
)

// The source emits only deterministic rows and then stays alive. No prompt or
// capture-derived data is used to construct the expected page.
func strongStaticPane(t *testing.T) *tmuxEnv {
	t.Helper()
	dir := t.TempDir()
	source := filepath.Join(dir, "emit.sh")
	body := `#!/bin/sh
cd "$(dirname "$0")" || exit 1
: > armed
while [ ! -e ready ]; do sleep 0.01; done
i=1
while [ $i -le 60 ]; do printf 'A%03d....................................\n' $i; i=$((i+1)); done
: > done
while [ ! -e stop ]; do sleep 0.05; done
`
	if err := os.WriteFile(source, []byte(body), 0o700); err != nil {
		t.Fatal(err)
	}
	quote := func(s string) string { return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'" }
	te := startTmuxEnv(t, "exec /bin/sh "+quote(source))
	waitStrongPane(t, te, dir, false)
	te.wsEnv.sendFrame(&protocol.Subscribe{Ref: te.ref(), Rows: 10, Cols: 40})
	if snap := te.readBinaryFrame(); snap.Kind != protocol.KindSnapshot || snap.Ref != te.ref() {
		t.Fatalf("initial snapshot: kind=%v ref=%q", snap.Kind, snap.Ref)
	}
	// Owner signal starts emission only after the subscribed 40x10 geometry is set.
	if err := os.WriteFile(filepath.Join(dir, "ready"), []byte("go\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.WriteFile(filepath.Join(dir, "stop"), []byte("stop\n"), 0o600) })
	waitStrongPane(t, te, dir, true)
	return te
}

func strongRunTmux(t *testing.T, te *tmuxEnv, args ...string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "tmux", append([]string{"-S", te.sock}, args...)...)
	cmd.Env = te.env
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("tmux %q: %v output=%q", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func waitStrongPane(t *testing.T, te *tmuxEnv, dir string, emitted bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	var metadata string
	var armed, done bool
	for time.Now().Before(deadline) {
		metadata = strongRunTmux(t, te, "display-message", "-p", "-t", te.paneID, "#{history_size} #{pane_height}")
		_, armErr := os.Stat(filepath.Join(dir, "armed"))
		_, doneErr := os.Stat(filepath.Join(dir, "done"))
		armed, done = armErr == nil, doneErr == nil
		if armed && (!emitted || done && metadata == "51 10") {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("static fixture: emitted=%t metadata=%q armed=%t done=%t", emitted, metadata, armed, done)
}

func strongRows(prefix string, first, last int) []string {
	rows := make([]string, 0, last-first+1)
	for i := first; i <= last; i++ {
		rows = append(rows, fmt.Sprintf("%s%03d....................................", prefix, i))
	}
	return rows
}

func strongReadScrollback(t *testing.T, te *tmuxEnv, reqID uint32, from int32, count uint32) (protocol.BinaryPayload, []byte) {
	t.Helper()
	te.wsEnv.sendFrame(&protocol.Scrollback{ReqID: reqID, Ref: te.ref(), FromLine: from, Count: count})
	deadline := time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
		typ, data, err := te.wsEnv.conn.Read(ctx)
		cancel()
		if err != nil {
			t.Fatalf("read req=%d: %v", reqID, err)
		}
		if typ != websocket.MessageBinary {
			continue
		}
		payload, err := protocol.DecodeBinary(data)
		if err != nil {
			t.Fatalf("decode req=%d: %v", reqID, err)
		}
		if payload.Kind == protocol.KindScrollback {
			return payload, data
		}
	}
	t.Fatalf("timed out waiting for scrollback req=%d ref=%q", reqID, te.ref())
	return protocol.BinaryPayload{}, nil
}

func testScrollbackConvergedRangeStrong(t *testing.T) {
	te := strongStaticPane(t)
	payload, _ := strongReadScrollback(t, te, 0x0e140001, -500, 100)
	if payload.Ref != te.ref() || payload.ReqID != 0x0e140001 {
		t.Fatalf("reply identity ref=%q req=%x, want ref=%q req=%x", payload.Ref, payload.ReqID, te.ref(), 0x0e140001)
	}
	if payload.FromLine != -51 || payload.LineCount != 51 {
		t.Fatalf("converged header from=%d lines=%d, want -51/51", payload.FromLine, payload.LineCount)
	}
	want := strings.Join(strongRows("A", 1, 51), "\n")
	if string(payload.Data) != want {
		t.Fatalf("converged content=%q, want deterministic oldest rows %q", payload.Data, want)
	}
}

func testScrollbackExactHeaderBytesStrong(t *testing.T) {
	te := strongStaticPane(t)
	reqID := uint32(0x0e140002)
	payload, frame := strongReadScrollback(t, te, reqID, -5, 3)
	if payload.Ref != te.ref() || payload.ReqID != reqID {
		t.Fatalf("reply identity ref=%q req=%x, want ref=%q req=%x", payload.Ref, payload.ReqID, te.ref(), reqID)
	}
	want := strings.Join(strongRows("A", 47, 49), "\n")
	if payload.FromLine != -5 || payload.LineCount != 3 || string(payload.Data) != want {
		t.Fatalf("decoded page from=%d lines=%d data=%q, want -5/3/%q", payload.FromLine, payload.LineCount, payload.Data, want)
	}
	if len(frame) < 5+len(payload.Ref)+12 {
		t.Fatalf("frame too short: %d", len(frame))
	}
	if !bytes.Equal(frame[:4], []byte{'R', 'A', 1, 3}) || int(frame[4]) != len(payload.Ref) {
		t.Fatalf("raw outer header=% x, want magic/version/kind/ref length", frame[:5])
	}
	off := 5 + len(payload.Ref)
	if got := binary.BigEndian.Uint32(frame[off : off+4]); got != reqID {
		t.Fatalf("raw req_id=%x, want %x", got, reqID)
	}
	if got := int32(binary.BigEndian.Uint32(frame[off+4 : off+8])); got != -5 {
		t.Fatalf("raw from_line=%d, want -5", got)
	}
	if got := binary.BigEndian.Uint32(frame[off+8 : off+12]); got != 3 {
		t.Fatalf("raw line_count=%d, want 3", got)
	}
	if !bytes.Equal(frame[off+12:], payload.Data) {
		t.Fatalf("raw body differs from decoded body: %q vs %q", frame[off+12:], payload.Data)
	}
}
