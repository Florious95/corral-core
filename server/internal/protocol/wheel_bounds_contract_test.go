package protocol_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/agentmirror/agentmirror/internal/protocol"
)

func TestScrollWheelDeltaBounds(t *testing.T) {
	for _, d := range []int32{257, -257, -2147483648, 256, -256, 1, -1, 0} {
		t.Run(fmt.Sprint(d), func(t *testing.T) {
			err := (protocol.ScrollWheel{Ref: "pane", Delta: d}).Validate()
			switch {
			case d == 0:
				if !errors.Is(err, protocol.ErrInvalidField) || !strings.Contains(err.Error(), "delta must be non-zero") {
					t.Fatalf("delta 0: want non-zero delta error; got %v", err)
				}
			case d < -256 || d > 256:
				if !errors.Is(err, protocol.ErrInvalidField) || !strings.Contains(err.Error(), "delta") {
					t.Fatalf("delta %d: want ErrInvalidField naming delta; got %v", d, err)
				}
			case err != nil:
				t.Fatalf("delta %d: unexpected error: %v", d, err)
			}
		})
	}
}
