// Package guirpc bridges native foreground Pi RPC through tmux, in the daemon.
// The pane runs only the official CLI; replay and projection are in memory.
// @consumes internal/bridge
// @contract
// @pre an exact native Pi process has been detected in a scoped pane
// @post clients receive bounded, sequence-numbered history and live records
// @err process loss, framing loss and input failure are visible to clients
// @inv no wrapper process or private filesystem socket is created
// @inv Existing agents are never reconfigured; history, client queues and the
// per-tool update rate are bounded; closing the pane reaps the child and removes
// every file the worker created.
package guirpc

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/agentmirror/agentmirror/internal/guitrace"
)

const (
	// MaxRecord bounds one protocol record, including base64 image inputs.
	MaxRecord = 32 << 20
	// History is compacted (superseded deltas are dropped), so these caps hold
	// long conversations; overflow is explicit through Ready.Truncated.
	maxHistoryBytes   = 8 << 20
	maxHistoryRecords = 4000
	clientQueue       = 256
	// Tool partial results are cumulative snapshots; relaying every chunk is
	// quadratic on slow links. The latest snapshot per tool wins per interval.
	toolUpdateInterval = 150 * time.Millisecond
	helloTimeout       = 5 * time.Second
	writeTimeout       = 5 * time.Second
)

// Hello is the first line a socket client writes.
type Hello struct {
	Type     string `json:"type"`
	Stream   string `json:"stream,omitempty"`
	AfterSeq uint64 `json:"after_seq,omitempty"`
	// Probe asks only for Ready; the worker closes after writing it.
	Probe bool `json:"probe,omitempty"`
	// Tail asks for live records only: no retained history is replayed (Ready.Reset).
	Tail bool `json:"tail,omitempty"`
}

// Ready is the first line the worker writes back. Records follow, one per
// line: {"seq":N,"ts":unix_ms,"event":{...}}.
type Ready struct {
	Type      string `json:"type"`
	Stream    string `json:"stream"`
	HeadSeq   uint64 `json:"head_seq"`
	Reset     bool   `json:"reset"`
	Truncated bool   `json:"truncated"`
	Running   bool   `json:"running"`
	Now       int64  `json:"now"`
	// Mode is what runs in the pane: "rpc" (structured, this stream) or "tui"
	// (Pi's own interactive UI on the same session; the stream is idle).
	Mode string `json:"mode,omitempty"`
}

type entry struct {
	seq  uint64
	kind string // event type
	key  string // toolCallId for tool records
	sub  string // assistantMessageEvent.type for message_update
	line []byte // encoded record line including '\n'
}

type client struct {
	ch    chan []byte
	close func()
}

type pendingUpdate struct {
	data  []byte
	timer *time.Timer
}

type worker struct {
	mu               sync.Mutex
	done             chan struct{}
	closeOnce        sync.Once
	stream           string
	seq              uint64
	history          []entry
	size             int
	truncatedThrough uint64
	truncated        bool
	running          bool
	msgStartSeq      uint64
	pending          map[string]*pendingUpdate
	lastTool         map[string]time.Time
	clients          map[*client]struct{}
	now              func() time.Time
	onRunning        func(bool)
	// Real work in flight, as the agent reports it: a turn, a compaction or queued input.
	compacting bool
	queued     int
	// The agent's own session identity (get_state), kept for an in-pane mode switch.
	sessionID            string
	sessionFile          string
	totalMessages        *int
	mode                 string
	catalogEpoch         uint64 // same-PID resets/mode changes invalidate read-only metadata
	catalogRevision      uint64 // changing back to an earlier list still invalidates old results
	catalogCommands      string // projected metadata only; excludes sourceInfo/body
	catalogCommandsOwner string
	catalogRequests      map[string]string // bounded request -> production generation, never a new query
	// Worker-internal commands ("worker:<n>") answer here, never to clients.
	waiters map[string]chan nativeResponse
	reqSeq  uint64
	// onSwitch performs a client's switch_mode; set by the supervisor.
	onSwitch     func(target string, force bool) (map[string]any, error)
	interactions map[string]*interaction

	sourceGeneration atomic.Uint64 // physical input/session/mode generation; never a history or live sequence
	windowSource     atomic.Pointer[piWindowSource]
	windowObservers  atomic.Int32 // permission presence; reserved before demand-created native startup
	nativeCancelMu   sync.Mutex
	nativeCancels    *nativeCancelLane
	inputGate        *nativeInputGate
	onNativeRecord   func(uint64, []byte) // immutable observer hook, before filtering/internal waiter delivery
	inputMu          sync.Mutex
	stdin            io.Writer
	switching        bool // inputMu: user input cannot race the switch's busy check.
}

func newWorker(stdin io.Writer) *worker {
	return &worker{
		stream:       newStreamID(),
		done:         make(chan struct{}),
		pending:      make(map[string]*pendingUpdate),
		lastTool:     make(map[string]time.Time),
		clients:      make(map[*client]struct{}),
		now:          time.Now,
		onRunning:    func(bool) {},
		stdin:        stdin,
		inputGate:    newNativeInputGate(),
		mode:         ModeRPC,
		waiters:      make(map[string]chan nativeResponse),
		interactions: make(map[string]*interaction),
	}
}

const (
	ModeRPC = "rpc"
	ModeTUI = "tui"
	// internalID prefixes the worker's own commands to the agent.
	internalID = "worker:"
)

var errNoAgent = errors.New("guirpc: no structured agent attached")

// ErrSwitching: user input refused because the pane's mode switch is in progress.
var ErrSwitching = errors.New("会话正在切换，输入未提交")

func newStreamID() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func (w *worker) isRunning() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.running
}

func (w *worker) send(data []byte) error { return w.sendInput(data, false) }

func (w *worker) sendUser(data []byte) error { return w.sendInput(data, true) }

func (w *worker) sendInput(data []byte, user bool) error {
	return w.sendInputInStream(data, user, "")
}

func (w *worker) sendInputInStream(data []byte, user bool, stream string) error {
	ctx, cancel := context.WithTimeout(context.Background(), writeTimeout)
	defer cancel()
	return w.sendInputContext(ctx, data, user, stream, nil)
}

// contextInput preserves one total capture deadline through verified native identity and input IO.
type contextInput interface {
	WriteContext(context.Context, []byte) (int, error)
}

func (w *worker) sendInputContext(ctx context.Context, data []byte, user bool, stream string, fence *nativeCaptureFence) error {
	var command struct {
		Type string `json:"type"`
	}
	_ = json.Unmarshal(data, &command)
	urgent := command.Type == "abort" || command.Type == "extension_ui_response"
	return w.inputGate.write(ctx, fence, urgent, func(writeCtx context.Context) error {
		return w.writeInput(writeCtx, data, user, stream)
	})
}

func (w *worker) writeInput(ctx context.Context, data []byte, user bool, stream string) error {
	w.inputMu.Lock()
	defer w.inputMu.Unlock()
	return w.writeInputLocked(ctx, data, user, stream)
}
func (w *worker) writeInputLocked(ctx context.Context, data []byte, user bool, stream string) error {
	if stream != "" {
		w.mu.Lock()
		current := stream == w.stream
		w.mu.Unlock()
		if !current {
			return errors.New("历史会话已切换，旧输入未提交")
		}
	}
	if user && w.switching {
		return ErrSwitching
	}
	if w.stdin == nil {
		return errNoAgent
	}
	line := append(append([]byte(nil), data...), '\n')
	if writer, ok := w.stdin.(contextInput); ok {
		_, err := writer.WriteContext(ctx, line)
		return err
	}
	_, err := w.stdin.Write(line)
	return err
}

func (w *worker) setSwitching(value bool) {
	w.inputMu.Lock()
	w.switching = value
	if value {
		w.bumpSourceGeneration()
	}
	w.inputMu.Unlock()
	if value {
		w.inputGate.invalidateCurrent()
	}
}

// setInput swaps the agent's stdin (nil while no structured agent runs).
func (w *worker) setInput(stdin io.Writer) {
	w.inputMu.Lock()
	w.stdin = stdin
	w.bumpSourceGeneration()
	w.inputMu.Unlock()
	w.inputGate.invalidateCurrent()
}

func (w *worker) bumpSourceGeneration() {
	w.sourceGeneration.Add(1)
	if source := w.windowSource.Load(); source != nil {
		source.invalidate()
	}
}

// nativeCommandError separates an explicit native rejection from transport loss.
type nativeCommandError struct {
	command, reason string
}

func (e *nativeCommandError) Error() string { return e.command + ": " + e.reason }

type nativeResponse struct {
	raw []byte
	err error // local reader failure; never inserted into native ingress or its ordinal
}

func (w *worker) rejectHistoryRecord(id string) bool {
	if !w.inputGate.rejectLargeQuery(id) {
		return false
	}
	w.mu.Lock()
	ch := w.waiters[id]
	w.mu.Unlock()
	if ch != nil {
		select {
		case ch <- nativeResponse{err: errNativeHistoryLimit}:
		default:
		}
	}
	return true
}

// request sends a worker-internal command and waits for the agent's response.
func (w *worker) request(command map[string]any, timeout time.Duration) (json.RawMessage, error) {
	return w.requestContext(context.Background(), command, timeout)
}

func (w *worker) requestContext(ctx context.Context, command map[string]any, timeout time.Duration) (json.RawMessage, error) {
	return w.requestContextInFence(ctx, command, timeout, nil)
}

func (w *worker) requestContextInFence(ctx context.Context, command map[string]any, timeout time.Duration, fence *nativeCaptureFence) (result json.RawMessage, requestErr error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	started := time.Now()
	kind, _ := command["type"].(string)
	switch kind {
	case "get_state", "get_messages", "get_entries", "get_commands", "switch_session", "new_session", "fork", "compact":
	default:
		kind = "other"
	}
	cause := "native_request_ok"
	received, decodeNS := 0, int64(0)
	stream := ""
	defer func() {
		if fence != nil && requestErr != nil {
			w.inputGate.mu.Lock()
			if fence.failure != nil {
				requestErr = fence.failure
				cause = "native_history_limit"
			}
			w.inputGate.mu.Unlock()
		}
		level := slog.LevelDebug
		if requestErr != nil {
			level = slog.LevelWarn
			if cause == "native_request_ok" {
				cause = "native_request_failed"
			}
		}
		guitrace.Log(level, cause, slog.String("layer", "native"), slog.String("stream", stream),
			slog.String("request_kind", kind), slog.Int("received_bytes", received), slog.Int64("decode_ns", decodeNS),
			slog.Int64("elapsed_ms", time.Since(started).Milliseconds()), slog.Int64("deadline_ms", timeout.Milliseconds()))
	}()
	if err := ctx.Err(); err != nil {
		cause = "native_request_cancelled"
		if errors.Is(err, context.DeadlineExceeded) {
			cause = "native_request_deadline"
		}
		return nil, err
	}
	w.mu.Lock()
	w.reqSeq++
	stream = w.stream
	id := internalID + strconv.FormatUint(w.reqSeq, 10)
	ch := make(chan nativeResponse, 1)
	w.waiters[id] = ch
	w.mu.Unlock()
	defer func() {
		w.mu.Lock()
		delete(w.waiters, id)
		delete(w.catalogRequests, id)
		w.mu.Unlock()
	}()
	if command["type"] == "get_commands" {
		w.rememberCatalogRequest(id)
	}
	command["id"] = id
	if fence != nil && kind == "get_entries" {
		if err := w.inputGate.bindQuery(fence, id); err != nil {
			return nil, err
		}
	} else if kind == "get_entries" || kind == "get_messages" {
		if err := w.inputGate.registerHistoryQuery(id); err != nil {
			return nil, err
		}
	}
	data, _ := json.Marshal(command)
	if err := w.sendInputContext(ctx, data, false, "", fence); err != nil {
		return nil, err
	}
	select {
	case reply := <-ch:
		if reply.err != nil {
			cause = "native_history_limit"
			return nil, reply.err
		}
		raw := reply.raw
		received = len(raw)
		decodeStarted := time.Now()
		var resp struct {
			Success bool            `json:"success"`
			Error   string          `json:"error"`
			Data    json.RawMessage `json:"data"`
		}
		decodeErr := json.Unmarshal(raw, &resp)
		decodeNS = time.Since(decodeStarted).Nanoseconds()
		if decodeErr != nil {
			cause = "native_decode_failed"
			return nil, errors.New("原生回复无法解析")
		}
		if !resp.Success {
			cause = "native_request_rejected"
			return nil, &nativeCommandError{command: fmt.Sprint(command["type"]), reason: resp.Error}
		}
		return resp.Data, nil
	case <-w.done:
		cause = "native_source_closed"
		return nil, errNoAgent
	case <-ctx.Done():
		cause = "native_request_cancelled"
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			cause = "native_request_deadline"
		}
		return nil, ctx.Err()
	case <-time.After(timeout):
		cause = "native_request_deadline"
		return nil, fmt.Errorf("%s: no response in %s", command["type"], timeout)
	}
}

// busy is real work the agent is doing or about to do.
func (w *worker) busy() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.running || w.compacting || w.queued > 0
}

func (w *worker) currentMode() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.mode
}

func (w *worker) setMode(mode string) {
	w.mu.Lock()
	if w.mode != mode {
		w.clearCatalogLocked()
	}
	w.mode = mode
	w.mu.Unlock()
}

func (w *worker) shutdown() {
	w.closeOnce.Do(func() { close(w.done) })
	if source := w.windowSource.Load(); source != nil {
		source.invalidate()
	}
	w.nativeCancelMu.Lock()
	lane := w.nativeCancels
	if lane != nil {
		lane.stop()
	}
	w.nativeCancelMu.Unlock()
	w.mu.Lock()
	w.cancelInteractionsLocked("连接已关闭，主机取消结果未确认")
	for key, p := range w.pending {
		p.timer.Stop()
		delete(w.pending, key)
	}
	for c := range w.clients {
		delete(w.clients, c)
		close(c.ch)
	}
	w.mu.Unlock()
	if lane != nil {
		lane.workers.Wait()
	}
}

// Extension dialogs use message:string, while turn records use an object.
type routingMessage struct {
	Role string `json:"role"`
}

func (m *routingMessage) UnmarshalJSON(raw []byte) error {
	var fields struct {
		Role string `json:"role"`
	}
	if len(raw) > 0 && raw[0] == '{' {
		if err := json.Unmarshal(raw, &fields); err != nil {
			return err
		}
		m.Role = fields.Role
	}
	return nil
}

// header is the routing subset of one agent record.
type header struct {
	Type       string          `json:"type"`
	ToolCallID string          `json:"toolCallId"`
	Command    string          `json:"command"`
	Success    *bool           `json:"success"`
	Method     string          `json:"method"`
	ID         string          `json:"id"`
	Message    *routingMessage `json:"message"`
	Update     *struct {
		Type string `json:"type"`
	} `json:"assistantMessageEvent"`
	Data *struct {
		Cancelled *bool `json:"cancelled"`
	} `json:"data"`
}

// ingest projects one stdout record for GUI clients. Records the GUI never
// renders (system prompts, duplicated tool results, extension chrome) are
// dropped here, which removes tens of KiB per turn from the phone link.
func (w *worker) ingest(raw []byte) {
	var h header
	if json.Unmarshal(raw, &h) != nil {
		return
	}
	if h.Type == "response" && (h.Command == "get_state" || h.Command == "get_session_stats") {
		if !strings.HasPrefix(h.ID, internalID) {
			var response struct {
				Data struct {
					ID string `json:"sessionId"`
				} `json:"data"`
			}
			_ = json.Unmarshal(raw, &response)
			w.mu.Lock()
			stale := w.sessionID != "" && response.Data.ID != "" && response.Data.ID != w.sessionID
			w.mu.Unlock()
			if stale {
				return
			}
		}
		w.noteSession(raw)
	}
	if h.Type == "response" && h.Command == "get_commands" {
		commands := catalogCommands(raw)
		w.mu.Lock()
		owner, tracked := w.catalogRequests[h.ID]
		delete(w.catalogRequests, h.ID)
		if tracked && owner == w.catalogOwnerLocked() && h.Success != nil && *h.Success {
			if w.catalogCommands != commands {
				w.catalogRevision++
				w.catalogCommands = commands
			}
			w.catalogCommandsOwner = owner
		}
		w.mu.Unlock()
	}
	if h.Type == "response" && strings.HasPrefix(h.ID, internalID) {
		w.mu.Lock()
		ch := w.waiters[h.ID]
		w.mu.Unlock()
		if ch != nil {
			select {
			case ch <- nativeResponse{raw: raw}:
			default:
			}
		}
		return
	}
	switch h.Type {
	case "message_start", "message_end":
		role := ""
		if h.Message != nil {
			role = h.Message.Role
		}
		if role == "system" || role == "toolResult" {
			return
		}
		w.mu.Lock()
		seq := w.publish(raw, entry{kind: h.Type}, true)
		if role == "assistant" {
			if h.Type == "message_start" {
				w.msgStartSeq = seq
			} else {
				w.compactMessage(w.msgStartSeq, seq)
				w.msgStartSeq = 0
			}
		}
		w.mu.Unlock()
	case "message_update":
		sub := ""
		if h.Update != nil {
			sub = h.Update.Type
		}
		data := withoutFields(raw, "usage")
		w.mu.Lock()
		w.publish(data, entry{kind: h.Type, sub: sub}, true)
		w.mu.Unlock()
	case "turn_start", "turn_end":
		// Turn boundaries are implied by messages and tool executions.
	case "agent_start", "agent_settled":
		w.mu.Lock()
		running := h.Type == "agent_start"
		changed := w.running != running
		w.running = running
		if !running {
			w.compacting = false
		}
		w.publish(raw, entry{kind: h.Type}, true)
		w.mu.Unlock()
		if changed {
			w.onRunning(running)
		}
	case "agent_end":
		w.mu.Lock()
		w.publish(onlyFields(raw, "type", "willRetry"), entry{kind: h.Type}, false)
		w.mu.Unlock()
	case "response":
		data := raw
		switch h.Command {
		case "get_commands":
			data = projectCommands(raw)
		case "get_state":
			data = projectState(raw)
		case "get_available_models", "set_model":
			data = projectModels(raw)
		case "get_session_stats":
			data = projectStats(raw)
		}
		runningChanged := false
		w.mu.Lock()
		w.publish(data, entry{kind: h.Type}, false)
		// RPC success alone cannot retire the old transcript: native must prove a non-cancelled change.
		if h.Command == "new_session" && h.Success != nil && *h.Success && h.Data != nil && h.Data.Cancelled != nil && !*h.Data.Cancelled {
			runningChanged = w.running
			w.running, w.compacting, w.queued = false, false, 0
			w.resetHistory()
			w.publish([]byte(`{"type":"session_reset"}`), entry{kind: "session_reset"}, true)
		}
		w.mu.Unlock()
		if runningChanged {
			w.onRunning(false)
		}
	case "tool_execution_update":
		w.mu.Lock()
		w.toolUpdate(raw, h.ToolCallID)
		w.mu.Unlock()
	case "tool_execution_end":
		w.mu.Lock()
		if p := w.pending[h.ToolCallID]; p != nil {
			p.timer.Stop()
			delete(w.pending, h.ToolCallID)
		}
		delete(w.lastTool, h.ToolCallID)
		w.removeHistory("tool_execution_update", h.ToolCallID)
		w.publish(raw, entry{kind: h.Type, key: h.ToolCallID}, true)
		w.mu.Unlock()
	case "queue_update":
		queued, _ := nativeQueuedCount(raw)
		var queue struct {
			Streaming *bool `json:"isStreaming"`
		}
		_ = json.Unmarshal(raw, &queue)
		w.mu.Lock()
		w.queued = queued
		if queue.Streaming != nil {
			w.running = *queue.Streaming
		}
		w.removeHistory(h.Type, "")
		w.publish(raw, entry{kind: h.Type}, true)
		w.mu.Unlock()
	case "compaction_start", "compaction_end":
		w.mu.Lock()
		w.compacting = h.Type == "compaction_start"
		w.publish(raw, entry{kind: h.Type}, true)
		w.mu.Unlock()
	case "extension_ui_request":
		switch h.Method {
		case "confirm", "select", "input", "editor", "permission":
			w.requestInteraction(raw)
			return
		case "notify", "setStatus", "setWidget", "setTitle", "set_editor_text":
		default:
			return
		}
		w.mu.Lock()
		w.publish(raw, entry{kind: h.Type}, true)
		w.mu.Unlock()
	default:
		w.mu.Lock()
		w.publish(raw, entry{kind: h.Type}, true)
		w.mu.Unlock()
	}
}

// nativeQueuedCount shares the existing two-array native semantics; callers never retain/log queue text.
func nativeQueuedCount(raw []byte) (int, error) {
	var queue struct {
		Steering []json.RawMessage `json:"steering"`
		FollowUp []json.RawMessage `json:"followUp"`
		Pending  *int              `json:"pendingMessageCount"` // actual ACP queue count; no invented queue payloads
	}
	err := json.Unmarshal(raw, &queue)
	if err == nil && queue.Pending != nil && *queue.Pending >= 0 {
		return *queue.Pending, nil
	}
	return len(queue.Steering) + len(queue.FollowUp), err
}

// noteSession keeps the agent's session identity from any get_state response.
func (w *worker) noteSession(raw []byte) {
	var resp struct {
		Success bool   `json:"success"`
		Command string `json:"command"`
		Data    struct {
			SessionID     string `json:"sessionId"`
			SessionFile   string `json:"sessionFile"`
			TotalMessages *int   `json:"totalMessages"`
			Streaming     *bool  `json:"isStreaming"`
			Compacting    *bool  `json:"isCompacting"`
			Pending       *int   `json:"pendingMessageCount"`
		} `json:"data"`
	}
	if json.Unmarshal(raw, &resp) != nil || !resp.Success {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if resp.Data.SessionID != "" {
		if w.sessionID != resp.Data.SessionID {
			w.clearCatalogLocked()
		}
		w.sessionID, w.sessionFile = resp.Data.SessionID, resp.Data.SessionFile
	}
	if resp.Command == "get_session_stats" {
		w.totalMessages = resp.Data.TotalMessages
	}
	if resp.Command == "get_state" {
		if resp.Data.Streaming != nil {
			w.running = *resp.Data.Streaming
		}
		if resp.Data.Compacting != nil {
			w.compacting = *resp.Data.Compacting
		}
		if resp.Data.Pending != nil {
			w.queued = *resp.Data.Pending
		}
	}
}

// publish assigns the next seq and fans the record out. Caller holds w.mu.
func (w *worker) publish(data []byte, e entry, retain bool) uint64 {
	if source := w.windowSource.Load(); source != nil {
		source.projected(data, e.kind)
	}
	w.seq++
	e.seq = w.seq
	e.line = encodeRecord(w.seq, w.now().UnixMilli(), data)
	if retain {
		w.appendHistory(e)
	}
	for c := range w.clients {
		select {
		case c.ch <- e.line:
		default:
			guitrace.Log(slog.LevelWarn, "live_queue_overflow", slog.String("layer", "local"),
				slog.String("stream", w.stream), slog.Int("queue_count", len(c.ch)), slog.Int("queue_count_limit", cap(c.ch)),
				slog.Uint64("seq", w.seq), slog.Int("frame_bytes", len(e.line)))
			// A reader that cannot keep up resumes with after_seq instead of
			// growing memory without bound.
			delete(w.clients, c)
			close(c.ch)
		}
	}
	return e.seq
}

func encodeRecord(seq uint64, ts int64, data []byte) []byte {
	line := make([]byte, 0, len(data)+48)
	line = append(line, `{"seq":`...)
	line = strconv.AppendUint(line, seq, 10)
	line = append(line, `,"ts":`...)
	line = strconv.AppendInt(line, ts, 10)
	line = append(line, `,"event":`...)
	line = append(line, data...)
	return append(line, '}', '\n')
}

func (w *worker) appendHistory(e entry) {
	if len(e.line) > maxHistoryBytes {
		w.truncatedThrough = e.seq
		w.truncated = true
		return
	}
	w.history = append(w.history, e)
	w.size += len(e.line)
	for w.size > maxHistoryBytes || len(w.history) > maxHistoryRecords {
		w.size -= len(w.history[0].line)
		w.truncatedThrough = w.history[0].seq
		w.truncated = true
		w.history[0] = entry{}
		w.history = w.history[1:]
	}
}

// compactMessage drops streaming deltas superseded by message_end. Block
// starts stay: they are tiny and carry the block timing.
func (w *worker) compactMessage(startSeq, endSeq uint64) {
	if startSeq == 0 {
		return
	}
	w.filterHistory(func(e entry) bool {
		return e.kind == "message_update" && e.seq > startSeq && e.seq < endSeq && !strings.HasSuffix(e.sub, "_start")
	})
}

func (w *worker) removeHistory(kind, key string) {
	w.filterHistory(func(e entry) bool { return e.kind == kind && e.key == key })
}

func (w *worker) filterHistory(drop func(entry) bool) {
	kept := w.history[:0]
	for _, e := range w.history {
		if drop(e) {
			w.size -= len(e.line)
			continue
		}
		kept = append(kept, e)
	}
	for i := len(kept); i < len(w.history); i++ {
		w.history[i] = entry{}
	}
	w.history = kept
}

// conversed: this projection has held at least one message (retained or truncated).
func (w *worker) conversed() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.truncated {
		return true
	}
	for _, e := range w.history {
		if e.kind == "message_end" {
			return true
		}
	}
	return false
}

func (w *worker) resetHistory() {
	w.clearCatalogLocked()
	w.cancelInteractionsLocked("会话已重置，已安全取消")
	w.resetReplayHistoryLocked()
}

// Compatibility hydration replaces only the legacy replay cache, not native/view ownership or permissions.
func (w *worker) resetReplayHistoryLocked() {
	for key, p := range w.pending {
		p.timer.Stop()
		delete(w.pending, key)
	}
	w.history = nil
	w.lastTool = make(map[string]time.Time)
	w.size = 0
	w.truncatedThrough = w.seq
	w.truncated = false
	w.msgStartSeq = 0
}

// toolUpdate rate-limits cumulative partial results per tool call. Caller
// holds w.mu; the deferred flush re-acquires it.
func (w *worker) toolUpdate(raw []byte, key string) {
	if p := w.pending[key]; p != nil {
		p.data = raw
		return
	}
	now := w.now()
	since := now.Sub(w.lastTool[key])
	if since >= toolUpdateInterval {
		w.lastTool[key] = now
		w.removeHistory("tool_execution_update", key)
		w.publish(raw, entry{kind: "tool_execution_update", key: key}, true)
		return
	}
	p := &pendingUpdate{data: raw}
	w.pending[key] = p
	p.timer = time.AfterFunc(toolUpdateInterval-since, func() {
		w.mu.Lock()
		defer w.mu.Unlock()
		if w.pending[key] != p {
			return
		}
		delete(w.pending, key)
		w.lastTool[key] = w.now()
		w.removeHistory("tool_execution_update", key)
		w.publish(p.data, entry{kind: "tool_execution_update", key: key}, true)
	})
}

// attach registers a live client and returns its Ready and replay atomically,
// so no record is lost or duplicated between replay and live delivery.
func (w *worker) attach(hello Hello, live bool) (Ready, [][]byte, *client) {
	w.mu.Lock()
	defer w.mu.Unlock()
	ready := Ready{
		Type:      "ready",
		Stream:    w.stream,
		HeadSeq:   w.seq,
		Truncated: w.truncated,
		Running:   w.running,
		Now:       w.now().UnixMilli(),
		Mode:      w.mode,
	}
	after := hello.AfterSeq
	if hello.Stream != w.stream || after < w.truncatedThrough || after > w.seq {
		ready.Reset = true
		after = 0
	}
	if hello.Tail {
		ready.Reset, after = true, w.seq
	}
	var replay [][]byte
	for _, e := range w.history {
		if e.seq > after {
			replay = append(replay, e.line)
		}
	}
	if !live {
		return ready, nil, nil
	}
	c := &client{ch: make(chan []byte, clientQueue)}
	w.clients[c] = struct{}{}
	return ready, replay, c
}

func (w *worker) detach(c *client) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if _, ok := w.clients[c]; ok {
		delete(w.clients, c)
		close(c.ch)
	}
	if len(w.clients) == 0 && w.windowObservers.Load() == 0 {
		w.cancelInteractionsLocked("已离开会话，已安全取消")
	}
}

func (w *worker) serve(ctx context.Context, conn net.Conn) {
	stopClose := context.AfterFunc(ctx, func() { conn.Close() })
	defer stopClose()
	defer conn.Close()
	scan := bufio.NewScanner(conn)
	scan.Buffer(make([]byte, 4096), MaxRecord)
	_ = conn.SetReadDeadline(time.Now().Add(helloTimeout))
	if !scan.Scan() {
		return
	}
	var hello Hello
	if json.Unmarshal(scan.Bytes(), &hello) != nil || hello.Type != "hello" {
		return
	}
	_ = conn.SetReadDeadline(time.Time{})
	ready, replay, c := w.attach(hello, !hello.Probe)
	if c != nil {
		w.mu.Lock()
		c.close = func() { _ = conn.Close() }
		_, attached := w.clients[c]
		w.mu.Unlock()
		if !attached {
			return
		}
	}
	write := func(line []byte) error {
		started := time.Now()
		_ = conn.SetWriteDeadline(started.Add(writeTimeout))
		n, err := conn.Write(line)
		if err != nil {
			cause := "local_write_error"
			if failure, ok := err.(net.Error); ok && failure.Timeout() {
				cause = "local_write_deadline"
			}
			queued := 0
			if c != nil {
				queued = len(c.ch)
			}
			guitrace.Log(slog.LevelWarn, cause, slog.String("layer", "local"), slog.String("stream", ready.Stream),
				slog.Int("frame_bytes", len(line)), slog.Int("written_bytes", n), slog.Int("live_queue_count", queued),
				slog.Int64("elapsed_ms", time.Since(started).Milliseconds()), slog.Int64("deadline_ms", writeTimeout.Milliseconds()))
		}
		return err
	}
	readyLine, _ := json.Marshal(ready)
	if write(append(readyLine, '\n')) != nil || c == nil {
		if c != nil {
			w.detach(c)
		}
		return
	}
	defer w.detach(c)
	go func() {
		for scan.Scan() {
			if !json.Valid(scan.Bytes()) {
				break
			}
			w.mu.Lock()
			current := w.stream == ready.Stream
			w.mu.Unlock()
			if !current {
				break
			}
			w.commandInStream(append([]byte(nil), scan.Bytes()...), ready.Stream)
		}
		conn.Close()
	}()
	for _, line := range replay {
		if write(line) != nil {
			return
		}
	}
	for {
		select {
		case <-ctx.Done():
			return
		case line, ok := <-c.ch:
			if !ok || write(line) != nil {
				return
			}
		}
	}
}

// command routes one client record: switch_mode is the worker's own; everything
// else goes to the structured agent, or fails visibly while none is attached.
func (w *worker) command(raw []byte) { w.commandInStream(raw, "") }

func (w *worker) commandInStream(raw []byte, stream string) {
	w.commandContext(context.Background(), raw, stream)
}

// The caller owns one bounded serial command lane. A mode switch completes before later native input.
func (w *worker) commandContext(ctx context.Context, raw []byte, stream string) {
	var c struct {
		ID    string `json:"id"`
		Type  string `json:"type"`
		Mode  string `json:"mode"`
		Force bool   `json:"force"`
	}
	_ = json.Unmarshal(raw, &c)
	if err := ctx.Err(); err != nil {
		w.respond(c.ID, c.Type, nil, err)
		return
	}
	w.mu.Lock()
	current := stream == "" || stream == w.stream
	w.mu.Unlock()
	if !current {
		w.respond(c.ID, c.Type, nil, errors.New("历史会话已切换，旧输入未提交"))
		return
	}
	if c.Type == "interaction_reply" {
		err := w.replyInteractionContext(ctx, raw)
		w.respond(c.ID, c.Type, nil, err)
		return
	}
	if c.Type == "switch_mode" {
		data, err := map[string]any(nil), errNoAgent
		if w.onSwitch != nil {
			data, err = w.onSwitch(c.Mode, c.Force)
		}
		w.respond(c.ID, c.Type, data, err)
		return
	}
	if c.Type == "get_commands" {
		w.rememberCatalogRequest(c.ID)
	}
	bounded, cancel := context.WithTimeout(ctx, writeTimeout)
	defer cancel()
	if err := w.sendInputContext(bounded, raw, true, stream, nil); err != nil {
		w.mu.Lock()
		delete(w.catalogRequests, c.ID)
		w.mu.Unlock()
		if errors.Is(err, errNoAgent) {
			err = errors.New("Agent 正在终端中运行，切回原生对话后再发送")
		}
		w.respond(c.ID, c.Type, nil, err)
	}
}

// respond publishes a worker-made response to every client (not retained).
func (w *worker) respond(id, command string, data map[string]any, err error) {
	resp := map[string]any{"type": "response", "id": id, "command": command, "success": err == nil}
	if err != nil {
		resp["error"] = err.Error()
	}
	if data != nil {
		resp["data"] = data
	}
	raw, _ := json.Marshal(resp)
	w.mu.Lock()
	w.publish(raw, entry{kind: "response"}, false)
	w.mu.Unlock()
}

// publishEvent fans a worker-made event out; retained ones survive reconnects.
func (w *worker) publishEvent(event map[string]any, retain bool) {
	raw, _ := json.Marshal(event)
	w.mu.Lock()
	w.publish(raw, entry{kind: fmt.Sprint(event["type"])}, retain)
	w.mu.Unlock()
}

func withoutFields(raw []byte, keys ...string) []byte {
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil {
		return raw
	}
	for _, key := range keys {
		delete(fields, key)
	}
	out, err := json.Marshal(fields)
	if err != nil {
		return raw
	}
	return out
}

func onlyFields(raw []byte, keys ...string) []byte {
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil {
		return raw
	}
	kept := make(map[string]json.RawMessage, len(keys))
	for _, key := range keys {
		if value, ok := fields[key]; ok {
			kept[key] = value
		}
	}
	out, err := json.Marshal(kept)
	if err != nil {
		return raw
	}
	return out
}

// projectCommands keeps what a slash-command sheet renders.
func projectCommands(raw []byte) []byte {
	var resp struct {
		ID      string `json:"id,omitempty"`
		Type    string `json:"type"`
		Command string `json:"command"`
		Success bool   `json:"success"`
		Error   string `json:"error,omitempty"`
		Data    struct {
			Commands []struct {
				Name         string `json:"name"`
				Description  string `json:"description,omitempty"`
				Source       string `json:"source,omitempty"`
				ArgumentHint string `json:"argumentHint,omitempty"`
				Input        *struct {
					Hint string `json:"hint,omitempty"`
				} `json:"input,omitempty"`
			} `json:"commands"`
		} `json:"data"`
	}
	if json.Unmarshal(raw, &resp) != nil {
		return raw
	}
	out, err := json.Marshal(resp)
	if err != nil {
		return raw
	}
	return out
}

// projectState keeps the header metadata; the full model object carries
// pricing tiers and endpoints the phone never shows.
func projectState(raw []byte) []byte {
	var resp struct {
		ID      string `json:"id,omitempty"`
		Type    string `json:"type"`
		Command string `json:"command"`
		Success bool   `json:"success"`
		Error   string `json:"error,omitempty"`
		Data    struct {
			Model               *modelSummary `json:"model,omitempty"`
			AgentProvider       string        `json:"agentProvider,omitempty"`
			ThinkingLevel       string        `json:"thinkingLevel,omitempty"`
			IsStreaming         bool          `json:"isStreaming"`
			IsCompacting        bool          `json:"isCompacting"`
			SessionName         string        `json:"sessionName,omitempty"`
			SessionID           string        `json:"sessionId,omitempty"`
			MessageCount        int           `json:"messageCount"`
			PendingMessageCount int           `json:"pendingMessageCount"`
		} `json:"data"`
	}
	if json.Unmarshal(raw, &resp) != nil {
		return raw
	}
	out, err := json.Marshal(resp)
	if err != nil {
		return raw
	}
	return out
}

// projectStats keeps Pi's session statistics verbatim (cost stays the native
// decimal literal) but drops sessionFile: the host path never reaches a phone.
func projectStats(raw []byte) []byte {
	var resp map[string]json.RawMessage
	var data map[string]json.RawMessage
	if json.Unmarshal(raw, &resp) != nil || json.Unmarshal(resp["data"], &data) != nil {
		return raw
	}
	delete(data, "sessionFile")
	resp["data"], _ = json.Marshal(data)
	out, err := json.Marshal(resp)
	if err != nil {
		return raw
	}
	return out
}

// modelSummary is what a model picker needs; pricing, endpoints and headers stay on the host.
type modelSummary struct {
	ID        string `json:"id"`
	Name      string `json:"name,omitempty"`
	Provider  string `json:"provider,omitempty"`
	Reasoning bool   `json:"reasoning,omitempty"`
}

// projectModels slims get_available_models (data.models) and set_model (data is one model).
func projectModels(raw []byte) []byte {
	var resp struct {
		ID      string          `json:"id,omitempty"`
		Type    string          `json:"type"`
		Command string          `json:"command"`
		Success bool            `json:"success"`
		Error   string          `json:"error,omitempty"`
		Data    json.RawMessage `json:"data,omitempty"`
	}
	if json.Unmarshal(raw, &resp) != nil {
		return raw
	}
	if len(resp.Data) > 0 {
		var data any
		if resp.Command == "set_model" {
			var model modelSummary
			if json.Unmarshal(resp.Data, &model) != nil {
				return raw
			}
			data = model
		} else {
			var list struct {
				Models []modelSummary `json:"models"`
			}
			if json.Unmarshal(resp.Data, &list) != nil {
				return raw
			}
			data = list
		}
		resp.Data, _ = json.Marshal(data)
	}
	out, err := json.Marshal(resp)
	if err != nil {
		return raw
	}
	return out
}
