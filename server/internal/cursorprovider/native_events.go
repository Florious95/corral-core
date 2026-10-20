package cursorprovider

// @consumes internal/cursoracp
// @contract
// @pre Notifications belong to the authenticated native session; callbacks commit synchronously.
// @post Native update/content types determine projections; background tools retain their original turn.
// @err Invalid scope/projection/backpressure becomes a visible gap and terminates the binding.
// @inv No hidden thinking, URL fetch, path read, model invocation or fire-and-forget projection.

import (
	"context"
	"encoding/json"
	"errors"
	"os"

	"github.com/agentmirror/agentmirror/internal/cursoracp"
)

func (a *Adapter) onNotification(ctx context.Context, message cursoracp.Message) {
	if err := a.begin(); err != nil {
		a.mu.Lock()
		if a.projectionErr == nil {
			a.projectionErr = errors.New("cursor provider: native notification gap during close")
		}
		a.mu.Unlock()
		return
	}
	defer a.ops.Done()
	a.notificationMu.Lock()
	defer a.notificationMu.Unlock()
	a.mu.Lock()
	target := a.nativeSession
	if target == "" && !a.options.NewSession {
		target = a.options.NativeSessionID
	}
	a.mu.Unlock()
	if message.Method == "session/update" && target != "" {
		var scope struct {
			SessionID string `json:"sessionId"`
		}
		if json.Unmarshal(message.Params, &scope) != nil || scope.SessionID == "" {
			a.failProjection(cursoracp.ErrInvalidMessage)
			return
		}
		if scope.SessionID != target {
			a.isolateNotification()
			return
		}
	}
	a.mu.Lock()
	mapper := a.mapper
	if len(message.Method) > 1024 {
		a.mu.Unlock()
		a.failProjection(ErrResourceBudget)
		return
	}
	weight := 2 * (len(message.Params) + len(message.Method))
	if mapper == nil {
		if len(a.startup) >= 64 || weight > (64<<20)-a.startupBytes {
			a.mu.Unlock()
			a.failProjection(cursoracp.ErrBackpressure)
			return
		}
		a.startup = append(a.startup, message)
		a.startupBytes += weight
		a.mu.Unlock()
		return
	}
	a.mu.Unlock()
	if err := a.projectNotification(message); err != nil {
		a.failProjection(err)
	}
}
func (a *Adapter) turn() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.active != nil {
		return a.active.TurnID
	}
	return ""
}
func (a *Adapter) markTurnStarted() error {
	a.mu.Lock()
	if a.active == nil {
		a.mu.Unlock()
		return nil
	}
	changed := a.state.State == "Ready"
	if changed {
		a.state.State = "Streaming"
		a.state.Reason = "turn_started"
	}
	if a.active.Phase == "pending" {
		a.active.Phase = "running"
		if err := a.saveOperation(*a.active); err != nil {
			a.mu.Unlock()
			return err
		}
	}
	a.mu.Unlock()
	if changed {
		return a.emitState()
	}
	return nil
}
func (a *Adapter) projectNotification(message cursoracp.Message) error {
	if message.Method == "cursor/update_todos" {
		_, err := a.receiveTodos(message.Params)
		return err
	}
	if message.Method != "session/update" {
		return a.emitFallback(message.Method, message.Params, "unsupported")
	}
	var scope struct {
		SessionID string `json:"sessionId"`
	}
	if json.Unmarshal(message.Params, &scope) != nil || scope.SessionID == "" {
		return cursoracp.ErrInvalidMessage
	}
	if scope.SessionID != a.nativeSession {
		a.isolateNotification()
		return nil
	}
	if len(message.Params) > 1<<20 {
		return a.emitFallback("cursor.session_update", message.Params, "oversized")
	}
	var params struct {
		SessionID string          `json:"sessionId"`
		Update    json.RawMessage `json:"update"`
	}
	if json.Unmarshal(message.Params, &params) != nil || params.SessionID != a.nativeSession || !present(params.Update) {
		return ErrForbidden
	}
	var update struct {
		Kind       string          `json:"sessionUpdate"`
		ToolCallID string          `json:"toolCallId"`
		Content    json.RawMessage `json:"content"`
		Status     string          `json:"status"`
		RawOutput  json.RawMessage `json:"rawOutput"`
	}
	if json.Unmarshal(params.Update, &update) != nil || update.Kind == "" {
		return a.emitFallback("cursor.session_update", params.Update, "invalid")
	}
	turn := a.turn()
	switch update.Kind {
	case "agent_thought_chunk":
		var content struct {
			Type string `json:"type"`
			Text string `json:"text"`
		}
		if json.Unmarshal(update.Content, &content) != nil || content.Type != "text" || turn == "" {
			return a.emitFallback("cursor.agent_thought_chunk", params.Update, "unsupported")
		}
		if err := a.markTurnStarted(); err != nil {
			return err
		}
		card, err := a.mapper.AppendThought(turn, content.Text)
		if err != nil {
			return err
		}
		if card != nil {
			return a.emitCard(*card)
		}
		return nil
	case "agent_message_chunk", "user_message_chunk":
		var content struct {
			Type string `json:"type"`
			Text string `json:"text"`
		}
		if json.Unmarshal(update.Content, &content) != nil || content.Type != "text" {
			return a.emitFallback("cursor."+update.Kind, params.Update, "unsupported")
		}
		if err := a.mapper.allowed("cursor."+update.Kind, params.Update); err != nil {
			return err
		}
		role := "assistant"
		if update.Kind == "user_message_chunk" {
			role = "user"
		}
		if turn != "" {
			if err := a.markTurnStarted(); err != nil {
				return err
			}
			if role == "assistant" {
				card, err := a.mapper.FinishThought(turn, "completed", "text_boundary")
				if err != nil {
					return err
				}
				if card != nil {
					if err := a.emitCard(*card); err != nil {
						return err
					}
				}
			}
		}
		if content.Text == "" {
			return nil
		}
		blob, err := a.options.Store.archive([]byte(content.Text), "text/plain")
		if err != nil {
			return err
		}
		return a.emit(Event{Kind: "text", Role: role, TurnID: turn, Text: preview(content.Text, 4096), Resource: blob})
	case "tool_call", "tool_call_update":
		// Initial calls bind once; late/background updates use the persisted
		// tool association rather than the currently mutable active-turn pointer.
		toolTurnKey := a.mapper.key("tool-turn", update.ToolCallID)
		var original struct {
			Turn string `json:"turn"`
		}
		err := a.options.Store.load(toolTurnKey, &original)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		if errors.Is(err, os.ErrNotExist) && update.Kind == "tool_call" && turn != "" && update.ToolCallID != "" {
			original.Turn = turn
			if err := a.options.Store.save(toolTurnKey, original); err != nil {
				return err
			}
			if err := a.markTurnStarted(); err != nil {
				return err
			}
			card, err := a.mapper.FinishThought(turn, "completed", "tool_boundary")
			if err != nil {
				return err
			}
			if card != nil {
				if err := a.emitCard(*card); err != nil {
					return err
				}
			}
		}
		cards, err := a.mapper.MapTool(params.Update)
		if err != nil {
			return err
		}
		for _, card := range cards {
			if err := a.emitCard(card); err != nil {
				return err
			}
		}
		if a.interactions != nil {
			return a.interactions.observeToolResult(update.ToolCallID, update.Status, update.RawOutput)
		}
		return nil
	default:
		return a.emitFallback("cursor."+update.Kind, params.Update, "unsupported")
	}
}
func (a *Adapter) emitFallback(providerType string, raw []byte, reason string) error {
	card, err := a.mapper.Fallback(providerType, raw, reason)
	if err != nil {
		return err
	}
	return a.emitCard(card)
}

func (a *Adapter) onRequest(ctx context.Context, message cursoracp.Message) (json.RawMessage, *cursoracp.RPCError) {
	if err := a.begin(); err != nil {
		return cancelledResponse(), nil
	}
	defer a.ops.Done()
	a.mu.Lock()
	owner := a.interactions
	mapper := a.mapper
	a.mu.Unlock()
	knownInteraction := message.Method == "session/request_permission" || message.Method == "cursor/create_plan" || message.Method == "cursor/ask_question"
	if owner == nil || mapper == nil {
		if knownInteraction {
			return cancelledResponse(), nil
		}
		return nil, &cursoracp.RPCError{Code: -32601, Message: "Native method unavailable during handshake"}
	}
	var scope struct {
		SessionID  string `json:"sessionId"`
		ToolCallID string `json:"toolCallId"`
		ToolCall   struct {
			ToolCallID string `json:"toolCallId"`
		} `json:"toolCall"`
	}
	if present(message.Params) && json.Unmarshal(message.Params, &scope) != nil {
		if knownInteraction {
			return cancelledResponse(), nil
		}
		return nil, &cursoracp.RPCError{Code: -32601, Message: "Unsupported native client method"}
	}
	if scope.SessionID != "" && scope.SessionID != a.nativeSession {
		a.failProjection(ErrForbidden)
		return cancelledResponse(), nil
	}
	turn := a.turn()
	toolID := scope.ToolCallID
	if toolID == "" {
		toolID = scope.ToolCall.ToolCallID
	}
	if toolID != "" {
		var old struct {
			Turn string `json:"turn"`
		}
		if a.options.Store.load(mapper.key("tool-turn", toolID), &old) == nil {
			turn = old.Turn
		}
	}
	if knownInteraction {
		eligible := a.options.HasQuestionnaireResponder != nil && a.options.HasQuestionnaireResponder()
		result, rpcErr := owner.Handle(ctx, message, turn, eligible)
		if err := owner.Err(); err != nil {
			a.mu.Lock()
			if a.projectionErr == nil {
				a.projectionErr = err
			}
			a.mu.Unlock()
		}
		return result, rpcErr
	}
	switch message.Method {
	case "cursor/update_todos":
		response, err := a.receiveTodos(message.Params)
		if err != nil {
			a.failProjection(err)
			return cancelledResponse(), nil
		}
		return response, nil
	case "cursor/task", "cursor/generate_image":
		if err := a.emitFallback(message.Method, message.Params, "unsupported"); err != nil {
			a.failProjection(err)
		}
		return cancelledResponse(), nil
	default:
		if err := a.emitFallback(message.Method, message.Params, "unsupported"); err != nil {
			a.failProjection(err)
		}
		// Unknown blocking client methods are answered, never silently hung.
		// Cancellation does not close the turn; only its native response can.
		if turn != "" && turn == a.turn() {
			a.mu.Lock()
			instance := a.state.InstanceID
			a.mu.Unlock()
			_ = a.Cancel(ctx, instance)
		}
		return nil, &cursoracp.RPCError{Code: -32601, Message: "Unsupported native client method"}
	}
}

func (a *Adapter) receiveTodos(raw json.RawMessage) (json.RawMessage, error) {
	if err := a.mapper.allowed("cursor/update_todos", raw); err != nil {
		return nil, err
	}
	var scope struct {
		SessionID string `json:"sessionId"`
	}
	if json.Unmarshal(raw, &scope) != nil {
		return cancelledResponse(), a.emitFallback("cursor/update_todos", raw, "invalid")
	}
	if scope.SessionID != "" && scope.SessionID != a.nativeSession {
		return nil, ErrForbidden
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil || fields == nil || fields["merge"] != nil && !present(fields["merge"]) {
		return cancelledResponse(), a.emitFallback("cursor/update_todos", raw, "invalid")
	}
	var request struct {
		Merge bool              `json:"merge"`
		Todos []json.RawMessage `json:"todos"`
	}
	if json.Unmarshal(raw, &request) != nil || request.Todos == nil || len(request.Todos) > 1024 {
		return cancelledResponse(), a.emitFallback("cursor/update_todos", raw, "invalid")
	}
	type todo struct {
		ID      string `json:"id"`
		Content string `json:"content"`
		Status  string `json:"status"`
	}
	parsed := []todo{}
	seen := map[string]bool{}
	for _, entry := range request.Todos {
		var value todo
		if json.Unmarshal(entry, &value) != nil || value.ID == "" || len(value.ID) > 1024 || seen[value.ID] || len(value.Content) > 8192 || len(value.Status) > 64 {
			return cancelledResponse(), a.emitFallback("cursor/update_todos", raw, "invalid")
		}
		seen[value.ID] = true
		parsed = append(parsed, value)
	}
	// Both reverse calls and notifications serialize this private snapshot.
	a.mu.Lock()
	current := []todo{}
	key := a.mapper.key("todos", "")
	if request.Merge {
		if err := a.options.Store.load(key, &current); err != nil && !errors.Is(err, os.ErrNotExist) {
			a.mu.Unlock()
			return nil, err
		}
	}
	index := map[string]int{}
	for i, value := range current {
		index[value.ID] = i
	}
	for _, value := range parsed {
		if at, ok := index[value.ID]; ok {
			current[at] = value
		} else {
			index[value.ID] = len(current)
			current = append(current, value)
		}
	}
	if len(current) > 1024 {
		a.mu.Unlock()
		return nil, ErrResourceBudget
	}
	err := a.options.Store.save(key, current)
	a.mu.Unlock()
	if err != nil {
		return nil, err
	}
	if err := a.emitFallback("cursor/update_todos", raw, "unsupported"); err != nil {
		return nil, err
	}
	return json.RawMessage(`{"outcome":{"outcome":"accepted"}}`), nil
}
