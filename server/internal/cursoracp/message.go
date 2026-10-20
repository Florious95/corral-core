// Package cursoracp implements the native ACP boundary, without Pi, WS, model
// invocation or process launch. Business authorization belongs to its caller.
package cursoracp

// @contract
// @pre Messages originate from a native JSON-RPC boundary, not terminal/stderr text.
// @post IDs and result=null retain field presence; encoding emits exactly one object.
// @err Invalid/ambiguous/oversized messages fail with a stable sentinel, without payload logs.
// @inv Decoding never executes provider data or grants permission.

import (
	"encoding/json"
	"errors"
	"fmt"
	"unicode/utf8"
)

// Sentinel errors distinguish protocol rejection, loss, cancellation and uncertainty.
var (
	ErrInvalidMessage = errors.New("cursor ACP: invalid native protocol message")
	ErrTruncatedFrame = errors.New("cursor ACP: EOF inside native frame")
	ErrClosed         = errors.New("cursor ACP: client closed")
	ErrOutcomeUnknown = errors.New("cursor ACP: native operation outcome unknown")
)

// Message preserves absent versus explicitly null JSON-RPC fields.
type Message struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *RPCError       `json:"error,omitempty"`
}

// RPCError retains native structured error details for authorized handling.
type RPCError struct {
	Code    int64           `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data,omitempty"`
}

// Error deliberately excludes native message/data, which may contain account
// details or host paths. Authorized projections can inspect the explicit fields.
func (e *RPCError) Error() string {
	return fmt.Sprintf("cursor ACP: native RPC error (code %d)", e.Code)
}

// Decode validates one complete native JSON object and rejects ambiguous keys.
func Decode(data []byte) (Message, error) {
	e, err := decodeEnvelope(data)
	if err != nil {
		return Message{}, err
	}
	return Message{JSONRPC: "2.0", ID: e.ID, Method: e.Method, Params: e.Params, Result: e.Result, Error: e.Error}, nil
}

// Encode validates and JSON-escapes one object without a trailing delimiter.
func Encode(message Message) ([]byte, error) {
	if !utf8.ValidString(message.JSONRPC) || !utf8.ValidString(message.Method) || !utf8.Valid(message.ID) || !utf8.Valid(message.Params) || !utf8.Valid(message.Result) || (message.Error != nil && (!utf8.ValidString(message.Error.Message) || !utf8.Valid(message.Error.Data))) {
		return nil, ErrInvalidMessage
	}
	if message.JSONRPC == "" {
		message.JSONRPC = "2.0"
	}
	data, err := json.Marshal(message)
	if err != nil {
		return nil, ErrInvalidMessage
	}
	if _, err := Decode(data); err != nil {
		return nil, err
	}
	return data, nil
}
