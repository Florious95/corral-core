package api

// whole_message_input_test.go: wire-level witnesses for the input routing of a
// sent message (ruling 2026-11-30: Enter on the phone only adds a line break;
// the Send button delivers the whole message, which the server submits with
// exactly one Enter). Isolated tmux socket, real API server, real WebSocket.
//
// The byte-exact oracle is a recorder pane: a program that turns on bracketed
// paste, puts its tty in raw mode and writes every byte it receives to a file,
// so the test sees exactly what the agent's input box would receive — the
// paste markers around a multi-line message, and every Enter.

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/agentmirror/agentmirror/internal/protocol"
	"github.com/coder/websocket"
)

// wireEvent is one server frame as a test client sees it: a control envelope
// (decoded raw, so S→C-only types such as pane_mode_changed are kept) or a
// decoded binary payload.
type wireEvent struct {
	control *rawEnvelope
	binary  *protocol.BinaryPayload
}

// collectUntil reads frames until stop accepts one (which is included) and
// returns everything read. It fails the test on timeout.
func collectUntil(t *testing.T, e *wsEnv, what string, stop func(wireEvent) bool) []wireEvent {
	t.Helper()
	deadline := time.Now().Add(8 * time.Second)
	var events []wireEvent
	for time.Now().Before(deadline) {
		ctx, cancel := context.WithDeadline(context.Background(), deadline)
		typ, data, err := e.conn.Read(ctx)
		cancel()
		if err != nil {
			t.Fatalf("waiting for %s: %v (read %d frames)", what, err, len(events))
		}
		var ev wireEvent
		if typ == websocket.MessageBinary {
			payload, err := protocol.DecodeBinary(data)
			if err != nil {
				t.Fatalf("decode binary while waiting for %s: %v", what, err)
			}
			ev.binary = &payload
		} else {
			var env rawEnvelope
			if err := json.Unmarshal(data, &env); err != nil {
				t.Fatalf("decode control %q while waiting for %s: %v", data, what, err)
			}
			ev.control = &env
		}
		events = append(events, ev)
		if stop(ev) {
			return events
		}
	}
	t.Fatalf("timed out waiting for %s (read %d frames)", what, len(events))
	return nil
}

// isInputAck matches the input_ack for reqID.
func isInputAck(reqID uint32) func(wireEvent) bool {
	return func(ev wireEvent) bool {
		if ev.control == nil || ev.control.Type != string(protocol.TypeInputAck) {
			return false
		}
		var ack protocol.InputAck
		return json.Unmarshal(ev.control.Payload, &ack) == nil && ack.ReqID == reqID
	}
}

// inputAckIn returns the input_ack for reqID among events.
func inputAckIn(t *testing.T, events []wireEvent, reqID uint32) protocol.InputAck {
	t.Helper()
	for _, ev := range events {
		if isInputAck(reqID)(ev) {
			var ack protocol.InputAck
			_ = json.Unmarshal(ev.control.Payload, &ack)
			return ack
		}
	}
	t.Fatalf("no input_ack for req_id %d", reqID)
	return protocol.InputAck{}
}

// sendAndAck sends one input frame and returns its input_ack.
func sendAndAck(t *testing.T, te *tmuxEnv, in protocol.Input) protocol.InputAck {
	t.Helper()
	te.wsEnv.sendFrame(&in)
	return inputAckIn(t, collectUntil(t, te.wsEnv, "input_ack", isInputAck(in.ReqID)), in.ReqID)
}

// paneModeFrames returns the pane_mode_changed frames among events.
func paneModeFrames(t *testing.T, events []wireEvent) []protocol.PaneModeChanged {
	t.Helper()
	var out []protocol.PaneModeChanged
	for _, ev := range events {
		if ev.control == nil || ev.control.Type != string(protocol.TypePaneModeChanged) {
			continue
		}
		var pmc protocol.PaneModeChanged
		if err := json.Unmarshal(ev.control.Payload, &pmc); err != nil {
			t.Fatalf("decode pane_mode_changed: %v", err)
		}
		out = append(out, pmc)
	}
	return out
}

// startRecorderEnv starts a pane whose program enables bracketed paste, puts
// its tty in raw mode with echo off, prints REC_READY, and appends every byte
// it receives to the returned log file. The test subscribes and waits for
// REC_READY in the mirror, which proves tmux has already parsed the bracketed
// paste switch printed before it.
func startRecorderEnv(t *testing.T) (*tmuxEnv, string) {
	t.Helper()
	dir := t.TempDir()
	logPath := filepath.Join(dir, "received.bin")
	script := filepath.Join(dir, "recorder.sh")
	quote := func(s string) string { return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'" }
	body := "#!/bin/sh\n" +
		"stty raw -echo\n" +
		"printf '\\033[?2004hREC_READY'\n" +
		"exec cat > " + quote(logPath) + "\n"
	if err := os.WriteFile(script, []byte(body), 0o700); err != nil {
		t.Fatalf("write recorder: %v", err)
	}
	te := startTmuxEnv(t, "exec "+quote(script))
	te.wsEnv.sendFrame(&protocol.Subscribe{Ref: te.ref(), Rows: 24, Cols: 80})
	te.waitForMirror("REC_READY")
	return te, logPath
}

// waitForRecorded waits until the recorder log holds at least len(want) bytes,
// then requires it to equal want exactly.
func waitForRecorded(t *testing.T, logPath, want string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	var got []byte
	for time.Now().Before(deadline) {
		got, _ = os.ReadFile(logPath)
		if len(got) >= len(want) {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	time.Sleep(100 * time.Millisecond) // let any extra byte (a second Enter) land
	got, _ = os.ReadFile(logPath)
	if !bytes.Equal(got, []byte(want)) {
		t.Fatalf("pane received %q, want exactly %q", got, want)
	}
}

// TestWholeMessageTextRunsOnceFromOneFrame: one text frame holding a whole
// command runs it on a bash pane, with no further frame, and it runs once.
func TestWholeMessageTextRunsOnceFromOneFrame(t *testing.T) {
	te := startTmuxEnv(t, "bash")
	te.wsEnv.sendFrame(&protocol.Subscribe{Ref: te.ref(), Rows: 24, Cols: 80})
	_ = te.readBinaryFrame() // snapshot

	const marker = "NOENTER_MARK_059"
	te.wsEnv.sendFrame(&protocol.Input{ReqID: 1, Ref: te.ref(), Text: "echo " + marker})
	if ia := te.waitForMirrorAndInputAck("\n"+marker, 1); !ia.OK {
		t.Fatalf("input_ack not ok: %s", ia.Reason)
	}

	time.Sleep(200 * time.Millisecond)
	screen, err := runTmuxCmd(te.env, te.sock, "capture-pane", "-p", "-t", te.paneID)
	if err != nil {
		t.Fatalf("capture-pane: %v\n%s", err, screen)
	}
	runs := 0
	for _, line := range strings.Split(screen, "\n") {
		if strings.TrimSpace(line) == marker {
			runs++
		}
	}
	if runs != 1 {
		t.Fatalf("command output lines = %d, want exactly 1 (one frame, one Enter); screen=%q", runs, screen)
	}
}

// TestWholeMessageBytesReachThePaneExactly pins the bytes the agent receives:
//   - a single-line message is one literal followed by exactly one Enter (CR);
//   - a multi-line message has its CR bytes removed and goes in as one
//     bracketed paste — each line break arrives inside the paste markers, so it
//     cannot submit early — followed by exactly one Enter;
//   - an empty text frame is one bare Enter.
//
// Each frame is acknowledged with ok true. tmux's paste writes every line
// break as CR, so a CR left in the message would show up as a doubled CR.
func TestWholeMessageBytesReachThePaneExactly(t *testing.T) {
	te, logPath := startRecorderEnv(t)

	for _, in := range []protocol.Input{
		{ReqID: 1, Ref: te.ref(), Text: "one line"},
		{ReqID: 2, Ref: te.ref(), Text: "MULTI_A_1\r\nMULTI_B_2"},
		{ReqID: 3, Ref: te.ref(), Text: ""},
	} {
		if ack := sendAndAck(t, te, in); !ack.OK || ack.Reason != "" {
			t.Fatalf("req %d: input_ack = %+v, want ok with no reason", in.ReqID, ack)
		}
	}
	waitForRecorded(t, logPath,
		"one line\r"+
			"\x1b[200~MULTI_A_1\rMULTI_B_2\x1b[201~\r"+
			"\r")
}

// TestWholeMessageTooLargeTypesNothing: text over the input limit is refused
// with too_large and nothing reaches the pane; the next frame lands alone.
func TestWholeMessageTooLargeTypesNothing(t *testing.T) {
	te, logPath := startRecorderEnv(t)
	te.wsEnv.srv.maxInput = 16 // same len > maxInput comparison as the default 1 MiB

	if ack := sendAndAck(t, te, protocol.Input{ReqID: 1, Ref: te.ref(), Text: strings.Repeat("a", 17)}); ack.OK || ack.Reason != protocol.InputFailTooLarge {
		t.Fatalf("oversize input_ack = %+v, want ok false, reason %q", ack, protocol.InputFailTooLarge)
	}
	if ack := sendAndAck(t, te, protocol.Input{ReqID: 2, Ref: te.ref(), Text: "Z"}); !ack.OK {
		t.Fatalf("fence input_ack = %+v, want ok", ack)
	}
	waitForRecorded(t, logPath, "Z\r")
}
