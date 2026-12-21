package guirpc

// WindowTransport is the capability boundary between a real bounded producer and HTTP/WS routing.
// @consumes internal/discovery
// @consumes internal/protocol
// @contract
// @pre verified native pane identity and unique view ID; optional interface never implies guessed support
// @post immutable bounded initial prefix, independent live commits and on-demand same-source pages
// @err page/source failure is local to the view and must not cancel its native process/healthy WS
// @inv Next does not queue legacy replay/serialized giant native records; Close owns only this view

import (
	"context"
	"encoding/json"

	"github.com/agentmirror/agentmirror/internal/discovery"
	"github.com/agentmirror/agentmirror/internal/protocol"
)

// WindowTransport is implemented only when the producer can honor the full windowed source contract.
type WindowTransport interface {
	OpenWindow(context.Context, discovery.Pane, string) (ConversationWindow, error)
}

// WindowReady binds a real native session/source to one projection watermark, never a request counter.
type WindowReady struct {
	Stream         string // internal native input fence; never a window history/live watermark
	SessionID      string
	SourceEpoch    string
	SnapshotSeq    uint64
	WindowToken    string
	HistorySupport string
	SourceOmitted  bool
	LiveRange      bool
	Running        bool
	Mode           string
}

// WindowChange contains exactly one ordered live batch or small native control record.
// Raw native transcript messages are not legal Controls; full bodies belong to History.
type WindowChange struct {
	Update       *protocol.ConversationUpdate
	Control      json.RawMessage
	ResyncReason string
}

// ConversationWindow owns one observer lease, not an agent or another network connection.
// API serializes page requests (one window + one body), validates source before/after reads and applies credit.
type ConversationWindow interface {
	Ready() WindowReady
	History(context.Context, protocol.ConversationHistoryRequest) (protocol.ConversationHistoryPage, error)
	Next(context.Context) (WindowChange, error)
	Command(context.Context, json.RawMessage) error
	Applied(sourceEpoch string, commitSeq uint64) error
	Valid() bool
	Close()
}
