package cursorprovider

// @consumes internal/cursoracp
// @contract
// @pre A native transport has a non-nil, already observed terminal cause.
// @post The visible state distinguishes protocol failure, real EOF and transport loss.
// @err No error text/body is copied into the public state reason.
// @inv A disposed binding does not claim that the user-owned Agent was cancelled.

import (
	"errors"
	"io"

	"github.com/agentmirror/agentmirror/internal/cursoracp"
)

func terminalReason(err error) string {
	if errors.Is(err, cursoracp.ErrInvalidMessage) {
		return "protocol_failed"
	}
	if errors.Is(err, io.EOF) {
		return "exited"
	}
	return "transport_lost"
}
