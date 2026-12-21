package api

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/coder/websocket"
)

// Synthetic error classifier tests; real WS/HTTP isolation remains an independent test gate.
func TestGUIWSReadCause(t *testing.T) {
	cases := []struct {
		err  error
		want string
	}{
		{fmt.Errorf("failed to handle control frame opPing: failed to write control frame opPong: failed to acquire lock: %w", context.DeadlineExceeded), "ws_control_write_deadline"},
		{fmt.Errorf("read: %w", context.DeadlineExceeded), "ws_read_deadline"},
		{websocket.CloseError{Code: websocket.StatusNormalClosure, Reason: "private peer content"}, "peer_close"},
		{context.Canceled, "ws_cancelled"},
		{errors.New("private error text"), "ws_read_error"},
	}
	for _, c := range cases {
		if got := wsReadCause(c.err); got != c.want {
			t.Fatalf("cause=%s want=%s", got, c.want)
		}
	}
}
