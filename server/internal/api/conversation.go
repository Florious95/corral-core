package api

// conversation.go multiplexes native Pi conversations over the existing /ws
// connection. Each subscription joins a daemon-local stream; the pane keeps
// its official command and JSON records are spliced without re-encoding.
//
// @consumes internal/guirpc
// @contract
// @pre the connection negotiated conversation_v1 in auth/auth_ack
// @post subscribe → conversation_ready + replay + live events, or
// conversation_closed{unavailable|exited|lost}; command → the agent's own
// response record, or a synthesized failed response; create → conversation_created
// @err invalid commands, oversized input and files outside uploadDir never reach the agent
// @inv no second network socket; terminal mirror paths are untouched; per-connection
// subscriptions are bounded and torn down with the connection

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/agentmirror/agentmirror/internal/discovery"
	"github.com/agentmirror/agentmirror/internal/guirpc"
	"github.com/agentmirror/agentmirror/internal/guitrace"
	"github.com/agentmirror/agentmirror/internal/nodeprobe"
	"github.com/agentmirror/agentmirror/internal/protocol"
)

const (
	maxConversationSubs     = 8
	conversationDialTimeout = 35 * time.Second
	conversationIOTimeout   = 5 * time.Second
	maxConversationImages   = 5
)

type conversationSub struct {
	ref        string
	conn       net.Conn
	ctx        context.Context
	cancel     context.CancelFunc
	writeMu    sync.Mutex
	switchable bool        // ready.mode is the D5 supervisor capability, not Pi's.
	terminal   atomic.Bool // a windowed subscriber served the live-only terminal stream (mode tui)
	mode       string
	stream     string
	viewID     string
	window     guirpc.ConversationWindow // convMu publication; observer only, never native ownership
	lease      *conversationWindowLease
	closeOnce  sync.Once
}

func (c *wsConn) conversationSub(ref string) *conversationSub {
	c.convMu.Lock()
	defer c.convMu.Unlock()
	return c.convSubs[ref]
}

func (c *wsConn) handleConversationSubscribe(s protocol.ConversationSubscribe) {
	if c.guiAborted.Load() {
		return
	}
	if s.HistoryMode == "windowed" && !c.conversationWindowCap.Load() {
		c.sendError(protocol.ErrCodeUnsupportedType, "conversation_window_v1 was not negotiated")
		return
	}
	c.stopConversation(s.Ref)
	entry := c.s.catalogEntry(s.Ref)
	if c.s.conversations == nil || entry == nil || (!entry.observation.Conversation && !c.s.conversations.Available(s.Ref)) {
		c.send(&protocol.ConversationClosed{Ref: s.Ref, Reason: protocol.ConversationUnavailable})
		return
	}
	c.convMu.Lock()
	if c.guiAborted.Load() || len(c.convSubs) >= maxConversationSubs {
		c.convMu.Unlock()
		c.send(&protocol.ConversationClosed{Ref: s.Ref, Reason: protocol.ConversationLost})
		return
	}
	ctx, cancel := context.WithCancel(c.ctx)
	sub := &conversationSub{ref: s.Ref, ctx: ctx, cancel: cancel}
	if s.HistoryMode == "windowed" {
		var err error
		sub.viewID, err = newConversationViewID()
		if err != nil {
			c.convMu.Unlock()
			cancel()
			c.send(&protocol.ConversationClosed{Ref: s.Ref, Reason: protocol.ConversationUnavailable})
			return
		}
	}
	c.convSubs[s.Ref] = sub
	c.convMu.Unlock()
	if sub.viewID != "" {
		go c.relayConversationWindow(sub, entry.pane)
		return
	}
	go c.relayConversation(sub, guirpc.Hello{Type: "hello", Stream: s.Stream, AfterSeq: s.AfterSeq})
}

func (c *wsConn) handleConversationUnsubscribe(u protocol.ConversationUnsubscribe) {
	c.stopConversation(u.Ref)
}

func (c *wsConn) stopConversation(ref string) {
	c.convMu.Lock()
	sub := c.convSubs[ref]
	delete(c.convSubs, ref)
	c.convMu.Unlock()
	if sub != nil {
		c.closeConversationSub(sub)
	}
}

func (c *wsConn) closeConversationSub(sub *conversationSub) {
	sub.closeOnce.Do(func() {
		sub.cancel()
		c.convCredit.retire(sub)
		c.convMu.Lock()
		lease := sub.lease
		c.convMu.Unlock()
		c.s.unregisterConversationWindow(sub.viewID)
		if lease != nil {
			lease.close()
		}
	})
}

func (c *wsConn) closeConversations() {
	c.convMu.Lock()
	subs := c.convSubs
	c.convSubs = make(map[string]*conversationSub)
	commands := c.convCommands
	c.convMu.Unlock()
	if commands != nil {
		commands.stop()
	}
	for _, sub := range subs {
		c.closeConversationSub(sub)
	}
}

// relayConversation owns one local stream, never an agent process. Native
// startup and replay run here without blocking the WebSocket read loop.
func (c *wsConn) relayConversation(sub *conversationSub, hello guirpc.Hello) {
	defer c.closeConversationSub(sub)
	started := time.Now()
	phase := "lookup"
	defer func() {
		level := slog.LevelWarn
		if sub.ctx.Err() != nil {
			level = slog.LevelDebug
		}
		guitrace.Log(level, "gui_relay_end", slog.String("layer", "local"), slog.Uint64("connection_generation", c.id),
			slog.String("ref_hash", guitrace.Ref(sub.ref)), slog.String("stream", sub.stream), slog.String("phase", phase),
			slog.Int64("elapsed_ms", time.Since(started).Milliseconds()), slog.Int("queue_count", len(c.sendCh)),
			slog.Int64("gui_outstanding_bytes", c.guiPendingBytes.Load()))
	}()
	entry := c.s.catalogEntry(sub.ref)
	if entry == nil {
		c.endConversation(sub, false)
		return
	}
	phase = "native_open"
	dialCtx, stop := context.WithTimeout(sub.ctx, conversationDialTimeout)
	local, err := c.s.conversations.Open(dialCtx, entry.pane)
	stop()
	if err != nil {
		c.endConversation(sub, false)
		return
	}
	defer local.Close()
	context.AfterFunc(sub.ctx, func() { local.Close() })
	phase = "local_hello_write"
	sub.writeMu.Lock()
	sub.conn = local
	line, _ := json.Marshal(hello)
	_ = local.SetWriteDeadline(time.Now().Add(conversationIOTimeout))
	_, err = local.Write(append(line, '\n'))
	sub.writeMu.Unlock()
	if err != nil {
		c.endConversation(sub, false)
		return
	}
	phase = "local_ready_read"
	scan := bufio.NewScanner(local)
	scan.Buffer(make([]byte, 64<<10), guirpc.MaxRecord+1024)
	if !scan.Scan() {
		c.endConversation(sub, false)
		return
	}
	var ready guirpc.Ready
	if json.Unmarshal(scan.Bytes(), &ready) != nil || ready.Type != "ready" {
		c.endConversation(sub, false)
		return
	}
	if hello.Tail && ready.Mode != guirpc.ModeTUI {
		phase = "terminal_left"
		c.endConversation(sub, true) // switched while opening: re-subscribe for the window
		return
	}
	sub.writeMu.Lock()
	sub.switchable = ready.Mode == guirpc.ModeRPC || ready.Mode == guirpc.ModeTUI
	sub.mode, sub.stream = ready.Mode, ready.Stream
	sub.writeMu.Unlock()
	c.sendConversationFrame(sub.ctx, mustFrame(&protocol.ConversationReady{
		Ref:              sub.ref,
		Stream:           ready.Stream,
		HeadSeq:          ready.HeadSeq,
		Reset:            ready.Reset,
		HistoryTruncated: ready.Truncated,
		Running:          ready.Running,
		ServerTimeMS:     ready.Now,
		Mode:             ready.Mode,
	}))
	phase = "local_event_read"
	prefix := conversationEventPrefix(sub.ref)
	for scan.Scan() {
		record := scan.Bytes()
		// Worker records are {"seq":N,"ts":T,"event":{...}}; splice the ref in
		// front instead of decoding and re-encoding agent JSON per token.
		if !bytes.HasPrefix(record, []byte(`{"seq":`)) {
			break
		}
		frame := make([]byte, 0, len(prefix)+len(record)+2)
		frame = append(frame, prefix...)
		frame = append(frame, record[1:]...)
		frame = append(frame, '}')
		if !c.sendConversationFrame(sub.ctx, frame) {
			return
		}
		if hello.Tail && leftTerminal(record) {
			break // lost: the subscriber re-subscribes and gets the structured agent's window
		}
	}
	c.endConversation(sub, true)
}

// relayConversationTerminal serves a windowed subscriber while the pane runs the
// agent's own TUI, which has no transcript window: a live-only stream carries
// ready (mode tui) and small control records, and ends as soon as the pane
// leaves the TUI.
func (c *wsConn) relayConversationTerminal(sub *conversationSub) {
	sub.terminal.Store(true)
	c.relayConversation(sub, guirpc.Hello{Type: "hello", Tail: true})
}

// leftTerminal reports a worker_mode record whose mode is no longer the TUI.
func leftTerminal(record []byte) bool {
	if !bytes.Contains(record, []byte(`"worker_mode"`)) {
		return false
	}
	var r struct {
		Event struct {
			Type string `json:"type"`
			Mode string `json:"mode"`
		} `json:"event"`
	}
	return json.Unmarshal(record, &r) == nil && r.Event.Type == "worker_mode" && r.Event.Mode != guirpc.ModeTUI
}

func conversationEventPrefix(ref string) []byte {
	quoted, _ := json.Marshal(ref)
	prefix := []byte(`{"v":` + strconv.Itoa(int(protocol.Version)) + `,"type":"` + string(protocol.TypeConversationEvent) + `","payload":{"ref":`)
	prefix = append(prefix, quoted...)
	return append(prefix, ',')
}

// endConversation reports why a stream ended unless the client already
// detached it. A live daemon bridge means resume with after_seq; otherwise
// the native process or bridge exited.
func (c *wsConn) endConversation(sub *conversationSub, attached bool) {
	if sub.ctx.Err() != nil {
		return
	}
	c.convMu.Lock()
	current := c.convSubs[sub.ref] == sub
	if current {
		delete(c.convSubs, sub.ref)
	}
	c.convMu.Unlock()
	if !current {
		return
	}
	reason := protocol.ConversationExited
	if attached && c.s.conversations.Available(sub.ref) {
		reason = protocol.ConversationLost
	}
	guitrace.Log(slog.LevelWarn, "gui_subscription_closed", slog.String("layer", "subscription"),
		slog.Uint64("connection_generation", c.id), slog.String("ref_hash", guitrace.Ref(sub.ref)),
		slog.String("stream", sub.stream), slog.String("reason", string(reason)), slog.Bool("attached", attached))
	c.send(&protocol.ConversationClosed{Ref: sub.ref, Reason: reason})
}

func mustFrame(typed protocol.Typed) []byte {
	body, err := protocol.MarshalFrame(typed)
	if err != nil {
		panic(err)
	}
	return body
}

// sendConversationFrame queues one text frame with backpressure. A full
// writer queue blocks this relay only; the worker then drops the slow socket
// and the client resumes with after_seq.
func (c *wsConn) sendConversationFrame(ctx context.Context, body []byte) bool {
	c.sendMu.RLock()
	defer c.sendMu.RUnlock()
	if c.catalogAborted.Load() || c.ctx.Err() != nil || ctx.Err() != nil {
		return false
	}
	// Count waiting admissions too: a full sendCh must not hide memory/age held by its relays.
	c.guiPendingBytes.Add(int64(len(body)))
	queued := false
	defer func() {
		if !queued {
			c.guiPendingBytes.Add(-int64(len(body)))
		}
	}()
	select {
	case c.sendCh <- wsMsg{typ: wsText, data: body, guiBytes: len(body), guiQueuedAt: time.Since(perfOrigin).Nanoseconds()}:
		queued = true
		return true
	case <-ctx.Done():
		return false
	case <-c.ctx.Done():
		return false
	}
}

func (c *wsConn) handleConversationCommand(cmd protocol.ConversationCommand) {
	if c.guiAborted.Load() {
		return
	}
	sub := c.conversationSub(cmd.Ref)
	if sub == nil {
		c.rejectConversationCommand(cmd, "", "conversation is not attached")
		return
	}
	// Bound admission before parsing or uploaded-file IO. Queue bytes include the in-flight head.
	size := len(cmd.Command) + len(cmd.Ref) + len(cmd.ID) + 128
	if size > conversationCommandBytes {
		c.rejectConversationCommand(cmd, "", "command is too large")
		return
	}
	if sub.viewID != "" {
		encoded, err := protocol.MarshalFrame(&cmd)
		if err != nil || len(encoded) > protocol.ConversationLiveBytes {
			c.rejectConversationCommand(cmd, "", "windowed command exceeds 16 KiB")
			return
		}
	}
	var header struct {
		Type string `json:"type"`
	}
	_ = json.Unmarshal(cmd.Command, &header)
	urgent := header.Type == "interaction_reply" || header.Type == "abort"
	if !c.commandLanes().enqueue(cmd.Ref, size, urgent, func(ctx context.Context) { c.runConversationCommand(ctx, cmd, sub) }) {
		c.rejectConversationCommand(cmd, header.Type, "command queue is full; input was not submitted")
	}
}

func (c *wsConn) runConversationCommand(ctx context.Context, cmd protocol.ConversationCommand, expected *conversationSub) {
	if current := c.conversationSub(cmd.Ref); current != expected || expected.ctx.Err() != nil || ctx.Err() != nil {
		c.rejectConversationCommand(cmd, "", "conversation changed; host result is unconfirmed")
		return
	}
	kind, forwarded, reason := c.s.conversationCommand(cmd.ID, cmd.Command)
	if reason != "" {
		c.rejectConversationCommand(cmd, kind, reason)
		return
	}
	sub := expected
	switcher, switches := c.s.conversations.(guirpc.SwitchTransport)
	switches = switches && kind == "switch_mode"
	c.convMu.Lock()
	window := sub.window
	c.convMu.Unlock()
	// A switch acts on the pane and retires this window itself, so it never waits for the
	// window to open; only input needs it (issue #94: re-entry raced the window's OpenWindow).
	if !switches && sub.viewID != "" && !sub.terminal.Load() && (window == nil || !window.Valid()) {
		c.rejectConversationCommand(cmd, kind, "window is not ready; input was not submitted")
		return
	}
	if current := c.conversationSub(cmd.Ref); current != expected || expected.ctx.Err() != nil || ctx.Err() != nil {
		c.rejectConversationCommand(cmd, kind, "conversation changed; input was not submitted")
		return
	}
	if kind == "list_sessions" || kind == "resume_session" || kind == "fork_points" || kind == "rewind_points" || kind == "fork_session" || kind == "clone_session" || kind == "rewind_session" || kind == "rename_session" || kind == "new_session" {
		// These admitted operations retire their own old window via beginHistory.
		// Keep the authenticated command-lane lifetime, not that observer's context.
		// Admission above and the native stream/owner guards still reject stale work.
		c.runConversationHistoryCommand(ctx, cmd, kind, forwarded, expected)
		return
	}
	sub.writeMu.Lock()
	switchable, stream, mode := sub.switchable, sub.stream, sub.mode
	sub.writeMu.Unlock()
	// Before this stream's ready the mode is unknown; the switcher then checks the pane itself.
	if kind == "switch_mode" && !switchable && (!switches || mode != "") {
		c.rejectConversationCommand(cmd, kind, "原生桥接模式不受支持，未转发给 Pi")
		return
	}
	if switches {
		// Not bound to this subscription: the switch itself retires it.
		c.runConversationSwitch(ctx, cmd, forwarded, switcher)
		return
	}
	ctx, cancel := context.WithCancel(ctx)
	stop := context.AfterFunc(expected.ctx, cancel)
	defer stop()
	defer cancel()
	err := errNotAttached
	if window != nil {
		err = window.Command(ctx, forwarded)
	} else if transport, ok := c.s.conversations.(guirpc.CommandTransport); ok {
		if entry := c.s.catalogEntry(cmd.Ref); entry != nil {
			err = transport.CommandConversation(ctx, entry.pane, stream, forwarded)
		}
	} else {
		sub.writeMu.Lock()
		if sub.conn != nil {
			_ = sub.conn.SetWriteDeadline(time.Now().Add(conversationIOTimeout))
			_, err = sub.conn.Write(append(forwarded, '\n'))
		}
		sub.writeMu.Unlock()
	}
	if err != nil {
		c.rejectConversationCommand(cmd, kind, "agent did not accept the command")
	}
}

var errNotAttached = os.ErrClosed

// runConversationSwitch answers switch_mode itself, correlated only by the client's
// id: a switch retires every window of the pane, including the one it arrived on.
func (c *wsConn) runConversationSwitch(ctx context.Context, cmd protocol.ConversationCommand, forwarded json.RawMessage, switcher guirpc.SwitchTransport) {
	var request struct {
		Mode  string `json:"mode"`
		Force bool   `json:"force"`
	}
	entry := c.s.catalogEntry(cmd.Ref)
	if json.Unmarshal(forwarded, &request) != nil || entry == nil {
		c.rejectConversationCommand(cmd, "switch_mode", "agent did not accept the command")
		return
	}
	started := time.Now()
	data, err := switcher.SwitchConversation(ctx, entry.pane, request.Mode, request.Force)
	guitrace.Log(slog.LevelInfo, "gui_mode_switch", slog.String("ref_hash", guitrace.Ref(cmd.Ref)),
		slog.String("target", request.Mode), slog.Bool("force", request.Force), slog.Bool("ok", err == nil),
		slog.Bool("busy", data["busy"] == true), slog.Int64("elapsed_ms", time.Since(started).Milliseconds()))
	response := map[string]any{"type": "response", "id": cmd.ID, "command": "switch_mode", "success": err == nil}
	if err != nil {
		response["error"] = err.Error()
	}
	if data != nil {
		response["data"] = data
	}
	event, _ := json.Marshal(response)
	c.sendGUIControl(&protocol.ConversationEvent{Ref: cmd.Ref, Event: event})
}

func (c *wsConn) rejectConversationCommand(cmd protocol.ConversationCommand, kind, reason string) {
	event, _ := json.Marshal(map[string]any{
		"type": "response", "id": cmd.ID, "command": kind, "success": false, "error": reason,
	})
	c.sendGUIControl(&protocol.ConversationEvent{Ref: cmd.Ref, Event: event})
}

// conversationCommand restricts clients to the commands the GUI uses and
// stamps the correlation id. Uploaded image paths must resolve inside this
// server's upload directory; arbitrary host files are never read.
func (s *Server) conversationCommand(id string, raw json.RawMessage) (string, []byte, string) {
	var command map[string]json.RawMessage
	if json.Unmarshal(raw, &command) != nil {
		return "", nil, "command must be a JSON object"
	}
	var kind string
	_ = json.Unmarshal(command["type"], &kind)
	switch kind {
	case "prompt", "steer", "follow_up", "abort", "clear_queue", "compact", "new_session", "get_state", "get_commands",
		"get_available_models", "get_available_thinking_levels":
	case "fork_points", "rewind_points", "list_sessions", "get_session_stats":
		command = map[string]json.RawMessage{"type": command["type"]}
	case "resume_session":
		var sessionID string
		var force bool
		if json.Unmarshal(command["sessionId"], &sessionID) != nil || sessionID == "" || len(sessionID) > 128 {
			return kind, nil, "sessionId is missing or malformed"
		}
		if raw := command["force"]; raw != nil && json.Unmarshal(raw, &force) != nil {
			return kind, nil, "force must be a boolean"
		}
		forceJSON, _ := json.Marshal(force)
		command = map[string]json.RawMessage{"type": command["type"], "sessionId": command["sessionId"], "force": forceJSON}
	case "clone_session", "fork_session", "rewind_session":
		var force bool
		if v := command["force"]; v != nil && json.Unmarshal(v, &force) != nil {
			return kind, nil, "force must be a boolean"
		}
		clean := map[string]json.RawMessage{"type": command["type"]}
		clean["force"], _ = json.Marshal(force)
		if kind != "clone_session" {
			var point string
			if json.Unmarshal(command["pointId"], &point) != nil || len(point) != 32 {
				return kind, nil, "pointId is missing or malformed"
			}
			clean["pointId"] = command["pointId"]
		}
		command = clean
	case "rename_session":
		var name string
		if json.Unmarshal(command["name"], &name) != nil || strings.TrimSpace(name) == "" || len([]rune(name)) > 160 {
			return kind, nil, "name must contain 1 to 160 characters"
		}
		command = map[string]json.RawMessage{"type": command["type"], "name": command["name"]}
	case "interaction_reply":
		var request string
		if json.Unmarshal(command["requestId"], &request) != nil || len(request) != 32 {
			return kind, nil, "requestId is missing or malformed"
		}
		clean := map[string]json.RawMessage{"type": command["type"], "requestId": command["requestId"]}
		for _, key := range []string{"cancelled", "confirmed", "confirmPermanent"} {
			if v := command[key]; v != nil {
				var b bool
				if json.Unmarshal(v, &b) != nil {
					return kind, nil, "decision flag must be a boolean"
				}
				clean[key] = v
			}
		}
		if v := command["value"]; v != nil {
			var value string
			if json.Unmarshal(v, &value) != nil || len(value) > 200000 {
				return kind, nil, "interaction value is too long"
			}
			clean["value"] = v
		}
		command = clean
	case "set_model":
		// Only a model Pi already lists can be named; Pi itself checks the provider's auth.
		var provider, modelID string
		if json.Unmarshal(command["provider"], &provider) != nil || json.Unmarshal(command["modelId"], &modelID) != nil ||
			!modelToken(provider) || !modelToken(modelID) {
			return kind, nil, "model is missing or malformed"
		}
		command = map[string]json.RawMessage{"type": command["type"], "provider": command["provider"], "modelId": command["modelId"]}
	case "switch_mode":
		// Handled by the daemon bridge, never forwarded as a Pi command.
		var mode string
		var force bool
		_ = json.Unmarshal(command["mode"], &mode)
		if raw := command["force"]; raw != nil && json.Unmarshal(raw, &force) != nil {
			return kind, nil, "force must be a boolean"
		}
		if mode != guirpc.ModeTUI && mode != guirpc.ModeRPC {
			return kind, nil, "mode is not supported"
		}
		forceJSON, _ := json.Marshal(force)
		command = map[string]json.RawMessage{"type": command["type"], "mode": command["mode"], "force": forceJSON}
	case "set_thinking_level":
		var level string
		_ = json.Unmarshal(command["level"], &level)
		switch level {
		case "off", "minimal", "low", "medium", "high", "xhigh", "max":
		default:
			return kind, nil, "thinking level is not supported"
		}
		command = map[string]json.RawMessage{"type": command["type"], "level": command["level"]}
	default:
		return kind, nil, "command is not available from the phone"
	}
	if kind == "prompt" || kind == "steer" || kind == "follow_up" {
		var message string
		if json.Unmarshal(command["message"], &message) != nil || len(message) > s.maxInput {
			return kind, nil, "message is missing or too long"
		}
	}
	if raw := command["attachment_paths"]; raw != nil {
		images, reason := s.conversationImages(kind, raw)
		if reason != "" {
			return kind, nil, reason
		}
		command["images"] = images
		delete(command, "attachment_paths")
	}
	idJSON, _ := json.Marshal(id)
	command["id"] = idJSON
	encoded, err := json.Marshal(command)
	if err != nil || len(encoded) >= guirpc.MaxRecord {
		return kind, nil, "command is too large"
	}
	return kind, encoded, ""
}

// modelToken accepts a provider or model id as Pi names them: short, printable, no spaces.
func modelToken(value string) bool {
	if value == "" || len(value) > 128 {
		return false
	}
	for _, r := range value {
		if r <= ' ' || r == 0x7f {
			return false
		}
	}
	return true
}

func (s *Server) conversationImages(kind string, raw json.RawMessage) (json.RawMessage, string) {
	var paths []string
	if (kind != "prompt" && kind != "steer" && kind != "follow_up") || json.Unmarshal(raw, &paths) != nil || len(paths) > maxConversationImages {
		return nil, "attachments are not allowed here"
	}
	dir, err := s.resolveUploadDir()
	if err == nil {
		dir, err = filepath.EvalSymlinks(dir)
	}
	if err != nil {
		return nil, "upload directory is unavailable"
	}
	images := make([]map[string]string, 0, len(paths))
	total := 0
	for _, path := range paths {
		actual, err := filepath.EvalSymlinks(path)
		if err != nil || filepath.Dir(actual) != dir {
			return nil, "attachment is not an uploaded file"
		}
		file, err := os.Open(actual)
		if err != nil {
			return nil, "attachment is unreadable"
		}
		data, err := io.ReadAll(io.LimitReader(file, s.maxUpload+1))
		file.Close()
		if err != nil || int64(len(data)) > s.maxUpload {
			return nil, "attachment is too large"
		}
		total += len(data)
		// Reserve the text budget and JSON/base64 framing before allocating an
		// encoded record the worker scanner would reject.
		if total > (guirpc.MaxRecord-s.maxInput-1024)*3/4 {
			return nil, "attachments are too large"
		}
		mime := http.DetectContentType(data)
		if mime != "image/jpeg" && mime != "image/png" && mime != "image/gif" && mime != "image/webp" {
			return nil, "only images can be attached"
		}
		images = append(images, map[string]string{"type": "image", "mimeType": mime, "data": base64.StdEncoding.EncodeToString(data)})
	}
	encoded, _ := json.Marshal(images)
	return encoded, ""
}

func (c *wsConn) handleConversationCreate(req protocol.ConversationCreate) {
	c.historyRequest(func(ctx context.Context) {
		result := c.s.createAgent(ctx, protocol.CreateAgent{
			ReqID: req.ReqID, Workspace: req.Workspace, AnchorRef: req.AnchorRef, Provider: req.Provider, Name: req.Name,
		}, true)
		c.sendGUIControl(&protocol.ConversationCreated{ReqID: result.ReqID, OK: result.OK, Ref: result.Ref, Name: result.Name, Reason: result.Reason})
	}, func(reason string) { c.sendGUIControl(&protocol.ConversationCreated{ReqID: req.ReqID, Reason: reason}) })
}

// identifyConversationWorkers marks verified native structured agents. The
// provider comes from native process identity, never inferred from JSON output.
// beginConversationDetection preserves compatibility with non-caching transports.
// @inv Scan completion, not ctx resource cleanup, decides proof publication.
func (s *Server) beginConversationDetection(ctx context.Context) (context.Context, func(bool)) {
	if generations, ok := s.conversations.(interface {
		BeginDetection(context.Context) (context.Context, func(bool))
	}); ok {
		return generations.BeginDetection(ctx)
	}
	return ctx, func(bool) {}
}

func (s *Server) identifyConversationWorkers(ctx context.Context, model *discovery.Model, observations map[string]nodeprobe.Observation) {
	if model == nil || s.conversations == nil {
		return
	}
	for _, workspace := range model.Workspaces {
		for _, pane := range workspace.Panes {
			// @inv A canceled generation cannot start more identity probes or publish a provider.
			if ctx.Err() != nil {
				return
			}
			ref := sessionRef(pane)
			var provider, mode string
			if moded, ok := s.conversations.(interface {
				DetectMode(context.Context, discovery.Pane) (string, string)
			}); ok {
				provider, mode = moded.DetectMode(ctx, pane)
			} else {
				provider = s.conversations.Detect(ctx, pane)
			}
			if ctx.Err() != nil {
				return
			}
			if provider == "" {
				continue
			}
			obs, ok := observations[ref]
			if !ok {
				obs = nodeprobe.Unknown()
			}
			obs.Provider = provider
			obs.Conversation = true
			obs.ConversationMode = mode
			if activity := s.conversations.Activity(ref); activity != "" {
				obs.Activity = activity
				obs.Health = protocol.SessionHealthNormal
			}
			observations[ref] = obs
		}
	}
}
