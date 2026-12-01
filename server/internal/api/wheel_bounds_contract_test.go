package api

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/agentmirror/agentmirror/internal/protocol"
)

func TestScrollWheelInvalidFieldKeepsSocketOpen(t *testing.T) {
	e := startWS(t, Options{Token: "test-token", Discoverer: scriptedDiscoverer{model: testModel()}, DisableNotifications: true})
	e.auth()
	frame := sendRawControl(t, e, `{"v":1,"type":"scroll_wheel","payload":{"ref":"fixture","delta":257}}`)
	var ef protocol.ErrorFrame
	if frame.Type != "error" || json.Unmarshal(frame.Payload, &ef) != nil {
		t.Fatalf("expected error frame, got %s %s", frame.Type, frame.Payload)
	}
	if ef.Code != "invalid_field" {
		t.Errorf("scroll_wheel code=%s, want invalid_field", ef.Code)
	} else if !strings.Contains(ef.Reason, "delta") {
		t.Errorf("invalid field reason does not name delta: %q", ef.Reason)
	}
	e.sendFrame(&protocol.List{ReqID: 73})
	for {
		if listing, ok := e.readControlDraining().(protocol.Listing); ok {
			if listing.ReqID != 73 {
				t.Fatalf("list reply req_id=%d, want 73", listing.ReqID)
			}
			return
		}
	}
}
