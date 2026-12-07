package api

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/agentmirror/agentmirror/internal/protocol"
	"github.com/coder/websocket"
)

func TestWSReadLimitCoversInputEncoding(t *testing.T) {
	e := startWS(t, Options{Token: "test-token", Discoverer: scriptedDiscoverer{model: testModel()}, ListInterval: time.Hour})
	e.auth()
	inputs := []protocol.Input{
		{Text: strings.Repeat("x", 40<<10)},
		{Text: strings.Repeat("x", 64<<10)},
		{Text: strings.Repeat("<", defaultMaxInputBytes)}, // six JSON bytes per logical byte
		{Bytes: make([]byte, defaultMaxInputBytes)},       // base64 expansion
	}
	for i, input := range inputs {
		input.ReqID, input.Ref = uint32(i+1), "not-subscribed"
		e.sendFrame(input)
		ack, ok := e.readControlDraining().(protocol.InputAck)
		// This test isolates transport/codec admission, not terminal injection.
		// The unknown ref must reach the handler, not close at the WS read limit.
		if !ok || ack.ReqID != input.ReqID || ack.OK || ack.Reason != protocol.InputFailNotSubscribed {
			t.Fatalf("encoded input %d did not reach routing: %+v", i, ack)
		}
	}
}

func TestWSReadLimitStillBoundsWireAllocation(t *testing.T) {
	const maxInput = 128
	e := startWS(t, Options{Token: "test-token", Discoverer: scriptedDiscoverer{model: testModel()}, ListInterval: time.Hour, MaxInputBytes: maxInput})
	e.auth()
	body, err := protocol.MarshalFrame(protocol.Input{ReqID: 1, Ref: "not-subscribed", Text: strings.Repeat("x", 6*maxInput+(64<<10)+1)})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := e.conn.Write(ctx, websocket.MessageText, body); err != nil {
		t.Fatalf("send oversized fixture: %v", err)
	}
	_, _, err = e.conn.Read(ctx)
	if websocket.CloseStatus(err) != websocket.StatusMessageTooBig {
		t.Fatalf("oversized wire message must close with 1009, got %v", err)
	}
}
