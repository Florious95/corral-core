package api

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/agentmirror/agentmirror/internal/bridge"
	"github.com/agentmirror/agentmirror/internal/protocol"
	"github.com/coder/websocket"
)

func TestRelayDoneWaitsForCleanup(t *testing.T) {
	for _, replace := range []bool{false, true} {
		name := "remove_old"
		if replace {
			name = "preserve_replacement"
		}
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithCancel(context.Background())
				cancel()
				entered, release := make(chan struct{}), make(chan struct{})
				old := &subscription{ref: "pane", relayDone: make(chan struct{}), restoreSize: func() {
					close(entered)
					<-release
				}}
				c := &wsConn{subs: map[string]*subscription{old.ref: old}}
				go c.relay(ctx, old, nil)
				synctest.Wait()
				select {
				case <-entered:
				default:
					t.Fatal("relay ended without restoring geometry")
				}
				select {
				case <-old.relayDone:
					t.Error("relayDone closed while geometry restore was blocked")
				default:
				}
				var want *subscription
				if replace {
					want = &subscription{ref: old.ref}
					c.subsMu.Lock()
					c.subs[old.ref] = want
					c.subsMu.Unlock()
				}
				close(release)
				synctest.Wait()
				select {
				case <-old.relayDone:
				default:
					t.Fatal("relayDone still open after cleanup")
				}
				if got := c.subs[old.ref]; got != want {
					t.Fatalf("subscription after old relay cleanup = %p, want %p", got, want)
				}
			})
		})
	}
}

func TestInputExactlyOneAckPerRequest(t *testing.T) {
	te := startTmuxEnv(t, "cat")
	subscribeAndDrain(te, 24, 80)
	e := te.wsEnv
	e.sendFrame(&protocol.Input{ReqID: 41, Ref: te.ref(), Text: "hello"})
	e.sendFrame(&protocol.Input{ReqID: 73, Ref: "not-subscribed", Text: "missing"})
	// The reader dispatches these requests serially. The missing subscribe's
	// error is an ordered end marker, not a timeout waiting for an extra ack.
	e.sendFrame(&protocol.Subscribe{Ref: "missing-sentinel-ref", Rows: 24, Cols: 80})
	var got []protocol.InputAck
	for {
		switch f := e.readControlDraining().(type) {
		case protocol.InputAck:
			got = append(got, f)
		case protocol.ErrorFrame:
			if f.Code != protocol.ErrCodeSessionNotFound {
				t.Fatalf("sentinel error = %+v", f)
			}
			want := []protocol.InputAck{{ReqID: 41, OK: true}, {ReqID: 73, Reason: protocol.InputFailNotSubscribed}}
			if !slices.Equal(got, want) {
				t.Fatalf("input receipts = %+v, want %+v", got, want)
			}
			return
		}
	}
}

func TestCodecErrorClassificationArms(t *testing.T) {
	e := startWS(t, Options{Token: "test-token", Discoverer: scriptedDiscoverer{model: testModel()}, DisableNotifications: true})
	e.auth()
	wantError := func(raw string, want protocol.ErrorCode) {
		t.Helper()
		frame := sendRawControl(t, e, raw)
		var got protocol.ErrorFrame
		if frame.Type != "error" || json.Unmarshal(frame.Payload, &got) != nil || got.Code != want {
			t.Fatalf("got %s %s, want error code %s", frame.Type, frame.Payload, want)
		}
	}
	wantError(`{"v":1,"type":"no_such_control_type","payload":{}}`, protocol.ErrCodeUnsupportedType)
	e.sendFrame(&protocol.List{ReqID: 81})
	if got, ok := e.readControlDraining().(protocol.Listing); !ok || got.ReqID != 81 {
		t.Fatal("unknown type must leave the socket open for listing req_id=81")
	}
	wantError(`{"v":2,"type":"list","payload":{"req_id":82}}`, protocol.ErrCodeUnsupportedVersion)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, _, err := e.conn.Read(ctx)
	if websocket.CloseStatus(err) != websocket.StatusProtocolError {
		t.Fatalf("after unsupported_version: %v, want WebSocket protocol-error close (1002)", err)
	}
}

func TestTextInputFailureAckMapping(t *testing.T) {
	dir := t.TempDir()
	const script = `#!/bin/sh
case "$3" in
display-message) echo 0;;
list-panes) echo '%14';;
send-keys) : > "$SEND_ATTEMPT"
	if [ -n "$FAILURE" ]; then echo "$FAILURE" >&2; exit 1; fi;;
*) exit 2;;
esac
`
	if err := os.WriteFile(filepath.Join(dir, "tmux"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	for _, tc := range []struct {
		name, stderr string
		want         protocol.InputAck
	}{
		{"pane_gone", "can't find pane: %14", protocol.InputAck{ReqID: 91, Reason: protocol.InputFailSessionNotFound}},
		{"generic_failure", "tmux: unexpected failure", protocol.InputAck{ReqID: 92, Reason: protocol.InputFailInjectFailed}},
		{"success", "", protocol.InputAck{ReqID: 93, OK: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("FAILURE", tc.stderr)
			attempt := filepath.Join(dir, tc.name)
			t.Setenv("SEND_ATTEMPT", attempt)
			const ref = "/fixture\x1f%14"
			s := &Server{log: discardLogger(), catalog: newSessionCatalog(), snapshot: &modelSnapshot{}, maxInput: 1024}
			s.catalog.byRef[ref] = &sessionEntry{ref: ref, bridge: bridge.NewPane("/fixture", "%14")}
			c := &wsConn{s: s, ctx: context.Background(), subs: map[string]*subscription{ref: {ref: ref}}, sendCh: make(chan wsMsg, 4)}
			c.authed.Store(true)
			c.handleInput(protocol.Input{Ref: ref, ReqID: tc.want.ReqID, Text: "hello"})
			if _, err := os.Stat(attempt); err != nil {
				t.Fatal("text injection did not reach the fake send-keys")
			}
			// Dispatch the same missing-subscribe fence as the WS journey.
			c.handleFrame([]byte(`{"v":1,"type":"subscribe","payload":{"ref":"missing-sentinel-ref","rows":24,"cols":80}}`), 0)
			if len(c.sendCh) != 2 {
				t.Fatalf("reply count = %d, want one input_ack plus the fence", len(c.sendCh))
			}
			ack, err := protocol.UnmarshalFrame((<-c.sendCh).data)
			if err != nil || ack != tc.want {
				t.Fatalf("text receipt=%+v err=%v, want %+v", ack, err, tc.want)
			}
			fence, err := protocol.UnmarshalFrame((<-c.sendCh).data)
			if ef, ok := fence.(protocol.ErrorFrame); err != nil || !ok || ef.Code != protocol.ErrCodeSessionNotFound {
				t.Fatalf("missing subscribe fence: %+v (%v)", fence, err)
			}
		})
	}
}
