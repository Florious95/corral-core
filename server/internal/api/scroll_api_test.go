package api

// scroll_api_test.go: API-layer tests for handleScrollWheel.
// All tests use an isolated tmux socket — production daemon and user tmux are
// never touched.
//
// T-api1: unsubscribed ref → ErrorFrame, no tmux contact
// T-api2: dead pane (InjectScroll fails) → ErrorFrame, failure visible
// T-api3: bare shell → scroll up and down → the pane stays out of copy mode and
//         no pane_mode_changed frame is sent (ruling 2026-11-30)
// T-api4: pane already in copy mode at the desk → scroll → mode and copy-mode
//         viewport unchanged, no pane_mode_changed frame

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/agentmirror/agentmirror/internal/protocol"
	"github.com/coder/websocket"
)

// rawEnvelope is a minimally decoded control frame for S→C-only types that
// are intentionally absent from the C→S UnmarshalFrame decoder (e.g.
// pane_mode_changed). Tests that need to read those frames use this instead of
// wsEnv.readControlDraining.
type rawEnvelope struct {
	V       int             `json:"v"`
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

// readNextControl reads control text frames, skipping binary mirror frames,
// until one arrives. It returns the raw envelope without going through
// UnmarshalFrame — safe for S→C-only frame types.
func readNextControl(t *testing.T, e *wsEnv) rawEnvelope {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		typ, data, err := e.conn.Read(ctx)
		cancel()
		if err != nil {
			t.Fatalf("readNextControl: %v", err)
		}
		if typ == websocket.MessageBinary {
			continue
		}
		var env rawEnvelope
		if err := json.Unmarshal(data, &env); err != nil {
			t.Fatalf("readNextControl: unmarshal %q: %v", data, err)
		}
		return env
	}
	t.Fatal("readNextControl: timed out")
	return rawEnvelope{}
}

// TestScrollWheelUnsubscribedReturnsError verifies that sending TypeScrollWheel
// for a ref the client has not subscribed to returns an error frame and does
// NOT inject anything into tmux. This tests the subscription gate in
// handleScrollWheel — the server must guard it, not crash, not silence.
func TestScrollWheelUnsubscribedReturnsError(t *testing.T) {
	te := startTmuxEnv(t, "sh")
	// Deliberately do NOT subscribe. The ref is valid in the catalog but
	// the client connection has no subscription for it.
	te.wsEnv.sendFrame(&protocol.ScrollWheel{Ref: te.ref(), Delta: -1})

	env := readNextControl(t, te.wsEnv)
	if env.Type != string(protocol.TypeError) {
		t.Fatalf("expected %q frame, got %q", protocol.TypeError, env.Type)
	}
	var ef protocol.ErrorFrame
	if err := json.Unmarshal(env.Payload, &ef); err != nil {
		t.Fatalf("decode ErrorFrame payload: %v", err)
	}
	if ef.Code != protocol.ErrCodeSessionNotFound {
		t.Errorf("error code = %q, want %q", ef.Code, protocol.ErrCodeSessionNotFound)
	}
}

// TestScrollWheelDeadPaneReturnsError verifies that when the tmux pane has
// been killed (InjectScroll returns ErrPaneNotFound or catalog miss), the
// server sends an ErrorFrame — the "failure visible" red line. The client must
// always get a visible response; silence is not acceptable.
func TestScrollWheelDeadPaneReturnsError(t *testing.T) {
	te := startTmuxEnv(t, "sh")

	// Subscribe first so the subscription gate passes.
	te.wsEnv.sendFrame(&protocol.Subscribe{Ref: te.ref(), Rows: 24, Cols: 80})
	te.readBinaryFrame() // snapshot — discard

	// Kill the pane while the subscription is live.
	runTmuxCmd(te.env, te.sock, "kill-pane", "-t", te.paneID)
	time.Sleep(100 * time.Millisecond) // let the kill propagate

	te.wsEnv.sendFrame(&protocol.ScrollWheel{Ref: te.ref(), Delta: -1})

	// Must receive an error frame (ErrCodeSessionNotFound or ErrCodeInternal
	// depending on which layer catches it), never silence.
	env := readNextControl(t, te.wsEnv)
	if env.Type != string(protocol.TypeError) {
		t.Fatalf("expected %q frame after dead-pane scroll, got %q", protocol.TypeError, env.Type)
	}
}

// scrollFence sends a scrollback request and collects every frame up to its
// reply. The connection handles frames in order, so every scroll_wheel sent
// before the fence has been handled once the reply arrives.
func scrollFence(t *testing.T, te *tmuxEnv, ref string, reqID uint32) []wireEvent {
	t.Helper()
	te.wsEnv.sendFrame(&protocol.Scrollback{ReqID: reqID, Ref: ref, FromLine: -1, Count: 1})
	return collectUntil(t, te.wsEnv, "scrollback fence", func(ev wireEvent) bool {
		return ev.binary != nil && ev.binary.Kind == protocol.KindScrollback && ev.binary.ReqID == reqID
	})
}

// paneFormat reads one tmux format for paneID straight from tmux.
func paneFormat(t *testing.T, te *tmuxEnv, paneID, format string) string {
	t.Helper()
	out, err := runTmuxCmd(te.env, te.sock, "display-message", "-p", "-t", paneID, format)
	if err != nil {
		t.Fatalf("display-message %q: %v\n%s", format, err, out)
	}
	return strings.TrimSpace(out)
}

// TestScrollWheelBareShellNeverEntersCopyMode: scrolling a bare shell from the
// phone, up or down, leaves it out of copy mode and sends no pane_mode_changed.
// Whether the server answers such a frame with an error or drops it is not
// ruled, so error frames are neither required nor refused here.
func TestScrollWheelBareShellNeverEntersCopyMode(t *testing.T) {
	te := startTmuxEnv(t, "sh")
	te.wsEnv.sendFrame(&protocol.Subscribe{Ref: te.ref(), Rows: 24, Cols: 80})
	te.readBinaryFrame() // snapshot

	for i, delta := range []int32{-1, -3, 2} {
		te.wsEnv.sendFrame(&protocol.ScrollWheel{Ref: te.ref(), Delta: delta})
		events := scrollFence(t, te, te.ref(), uint32(100+i))
		if pmc := paneModeFrames(t, events); len(pmc) != 0 {
			t.Fatalf("delta=%d: got pane_mode_changed %+v, want none", delta, pmc)
		}
		if got := paneFormat(t, te, te.paneID, "#{pane_in_mode}"); got != "0" {
			t.Fatalf("delta=%d: pane_in_mode = %q, want 0", delta, got)
		}
	}
}

// TestScrollWheelLeavesDeskCopyModeUntouched: a plain pane put into copy mode
// at the desk keeps that mode and its copy-mode viewport when the phone
// scrolls, and no pane_mode_changed is sent.
func TestScrollWheelLeavesDeskCopyModeUntouched(t *testing.T) {
	te := startScrollEnv(t) // 40x10 pane with 160 numbered rows of history
	if _, err := runTmuxCmd(te.env, te.sock, "copy-mode", "-t", te.paneID); err != nil {
		t.Fatalf("enter copy-mode: %v", err)
	}
	if _, err := runTmuxCmd(te.env, te.sock, "send-keys", "-X", "-N", "5", "-t", te.paneID, "scroll-up"); err != nil {
		t.Fatalf("position copy-mode history: %v", err)
	}
	before := paneFormat(t, te, te.paneID, "#{pane_in_mode} #{scroll_position}")
	if !strings.HasPrefix(before, "1 ") || before == "1 0" {
		t.Fatalf("precondition: want copy mode with a non-zero scroll position, got %q", before)
	}

	for i, delta := range []int32{-1, 3} {
		te.wsEnv.sendFrame(&protocol.ScrollWheel{Ref: te.ref(), Delta: delta})
		events := scrollFence(t, te, te.ref(), uint32(200+i))
		if pmc := paneModeFrames(t, events); len(pmc) != 0 {
			t.Fatalf("delta=%d: got pane_mode_changed %+v, want none", delta, pmc)
		}
		if got := paneFormat(t, te, te.paneID, "#{pane_in_mode} #{scroll_position}"); got != before {
			t.Fatalf("delta=%d: mode/scroll position = %q, want unchanged %q", delta, got, before)
		}
	}
}
