package guirpc

// Pi active ownership survives the native prefix cut; it is not a second transcript replay.
// @consumes internal/protocol
// @contract
// @pre serialized pre-filter native ingress, real source epoch and shared bounded source-cache budget
// @post partial assistant and a real tool occurrence keep one stream-local owner through completion
// @err ambiguity/capacity failure is local source loss; never cancel the native process or approve input
// @inv execution_end is retained until toolResult message_end; cold deltas are explicitly observed_suffix

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/agentmirror/agentmirror/internal/protocol"
)

type piLiveCell struct {
	item           protocol.ConversationHistoryItem
	body           string
	arguments      json.RawMessage
	output         string
	callID         string // private actual native occurrence key; association also requires its source/assistant owner
	assistantEnded bool
	bodyKnown      bool
	orphanResult   bool // authoritative final output, but native call/arguments still require prefix association
	needsPrefix    bool // missed execution owner: only the captured native call can prove its occurrence
}

func (c piLiveCell) charge() int64 {
	return int64(len(c.item.ID) + len(c.item.OrderKey) + len(c.item.Summary) + len(c.item.ToolName) + len(c.body) + len(c.arguments) + len(c.output) + len(c.callID) + 512)
}

type piLiveTurn struct {
	ordinal uint64
	partial bool
	blocks  map[int]string
}
type piLiveDelta struct {
	upserts []piLiveCell
	removes []string
	state   *protocol.ConversationLiveState
}
type piLiveOwner struct {
	epoch                   string
	budget                  *windowCacheBudget
	cells                   map[string]piLiveCell
	tools                   map[string]string
	assistant, user, custom *piLiveTurn
	retired                 map[string]bool // completed, but still charged until explicit projection/prefix handoff
	running, compacting     bool
	queued                  int
	omitted                 bool
}

func newPiLiveOwner(epoch string, budget *windowCacheBudget) *piLiveOwner {
	return &piLiveOwner{epoch: epoch, budget: budget, cells: map[string]piLiveCell{}, tools: map[string]string{}, retired: map[string]bool{}}
}
func (p *piLiveOwner) close() {
	for id, cell := range p.cells {
		p.budget.release(cell.charge())
		delete(p.cells, id)
	}
	clear(p.tools)
	p.assistant, p.user, p.custom = nil, nil, nil
	clear(p.retired)
}
func (p *piLiveOwner) put(cell piLiveCell) error {
	old, exists := p.cells[cell.item.ID]
	cost := cell.charge()
	if exists {
		cost -= old.charge()
	}
	if cost > 0 && !p.budget.reserve(cost) {
		p.omitted = true
		return HistoryError("too_large")
	}
	if cost < 0 {
		p.budget.release(-cost)
	}
	p.cells[cell.item.ID] = cell
	return nil
}
func (p *piLiveOwner) drop(id string) {
	if cell, exists := p.cells[id]; exists {
		p.budget.release(cell.charge())
		delete(p.cells, id)
		delete(p.retired, id)
		if cell.callID != "" && p.tools[cell.callID] == id {
			delete(p.tools, cell.callID)
		}
	}
}
func (p *piLiveOwner) turn(ordinal uint64, partial bool) *piLiveTurn {
	return &piLiveTurn{ordinal: ordinal, partial: partial, blocks: map[int]string{}}
}
func (p *piLiveOwner) key(turn *piLiveTurn, index int) string {
	return fmt.Sprintf("live:%s:%016x:%08x", p.epoch, turn.ordinal, index)
}
func (p *piLiveOwner) initializeCell(turn *piLiveTurn, index int, kind string) piLiveCell {
	id := p.key(turn, index)
	cell, exists := p.cells[id]
	if !exists {
		cell = piLiveCell{item: protocol.ConversationHistoryItem{ID: id, OrderKey: fmt.Sprintf("z:%016x:%08x", turn.ordinal, index), Kind: kind, BodyState: "complete", Streaming: true}, bodyKnown: !turn.partial}
	}
	if turn.partial {
		cell.item.ContentState = "observed_suffix"
		cell.bodyKnown = false
	}
	return cell
}
func (p *piLiveOwner) keep(turn *piLiveTurn, index int, cell piLiveCell, delta *piLiveDelta) error {
	cell.item.ToolID = ""
	if cell.callID != "" {
		if id, exists := p.tools[cell.callID]; exists && id != cell.item.ID {
			return HistoryError("source_unavailable")
		}
		cell.item.ToolID = cell.item.ID
	}
	if err := p.put(cell); err != nil {
		return err
	}
	turn.blocks[index] = cell.item.ID
	if cell.callID != "" {
		p.tools[cell.callID] = cell.item.ID
	}
	delta.upserts = append(delta.upserts, cell)
	return nil
}
func (p *piLiveOwner) snapshot() []piLiveCell {
	cells := make([]piLiveCell, 0, len(p.cells))
	for id, cell := range p.cells {
		if !p.retired[id] {
			cells = append(cells, cell)
		}
	}
	sort.Slice(cells, func(i, j int) bool { return cells[i].item.OrderKey < cells[j].item.OrderKey })
	return cells // values/strings/raw argument slices are immutable; future ingress replaces, never mutates
}

// prefixActiveSnapshot is legal only at the protected matching native query ingress:
// completed toolResult records <=F belong to the native prefix, not a second active card.
func (p *piLiveOwner) prefixActiveSnapshot() []piLiveCell {
	active := p.snapshot()
	kept := active[:0]
	for _, cell := range active {
		if !cell.orphanResult {
			kept = append(kept, cell)
		}
	}
	return kept
}
func (p *piLiveOwner) prefixCovered() []string {
	var ids []string
	for id, cell := range p.cells {
		if p.retired[id] || cell.orphanResult {
			ids = append(ids, id)
		}
	}
	return ids
}

// releaseCompleted requires a real accepted projection/body-cache handoff, or validated same-F prefix.
// Another native record arriving is NOT an acknowledgement and must not release this payload.
func (p *piLiveOwner) releaseCompleted(ids []string) {
	for _, id := range ids {
		if cell, exists := p.cells[id]; exists && (p.retired[id] || cell.orphanResult) {
			p.drop(id)
		}
	}
}

type piLiveBody struct {
	text      string
	arguments json.RawMessage
}

// Sanitize one native message before invoking the existing history render rules. No opaque metadata/image bytes survive.
func liveRenderedMessage(raw json.RawMessage) (piSessionEntry, map[int]piLiveBody, error) {
	var message nativeMessage
	if json.Unmarshal(raw, &message) != nil {
		return piSessionEntry{}, nil, HistoryError("source_unavailable")
	}
	bodies := map[int]piLiveBody{}
	contentCount := 1
	var plain string
	if json.Unmarshal(message.Content, &plain) == nil {
		bodies[0] = piLiveBody{text: plain}
	} else {
		var blocks []json.RawMessage
		if len(message.Content) != 0 && string(message.Content) != "null" && json.Unmarshal(message.Content, &blocks) != nil {
			return piSessionEntry{}, nil, HistoryError("source_unavailable")
		}
		contentCount = len(blocks)
		clean := make([]any, 0, len(blocks))
		var userText strings.Builder
		parts := 0
		for index, rawBlock := range blocks {
			var block struct {
				nativeContentBlock
				Arguments json.RawMessage `json:"arguments"`
			}
			if json.Unmarshal(rawBlock, &block) != nil {
				return piSessionEntry{}, nil, HistoryError("source_unavailable")
			}
			switch block.Type {
			case "text":
				clean = append(clean, map[string]any{"type": "text", "text": block.Text})
				bodies[index] = piLiveBody{text: block.Text}
				if parts > 0 {
					userText.WriteByte('\n')
				}
				parts++
				userText.WriteString(block.Text)
			case "thinking":
				clean = append(clean, map[string]any{"type": "thinking", "thinking": block.Thinking, "redacted": block.Redacted})
				bodies[index] = piLiveBody{text: block.Thinking}
			case "toolCall":
				clean = append(clean, map[string]any{"type": "toolCall", "id": block.ID, "name": block.Name})
				bodies[index] = piLiveBody{arguments: block.Arguments}
			case "image":
				clean = append(clean, map[string]string{"type": "image"})
			default:
				clean = append(clean, map[string]string{"type": block.Type})
			}
		}
		if message.Role != "assistant" {
			bodies[0] = piLiveBody{text: userText.String()}
		}
		message.Content, _ = json.Marshal(clean)
	}
	if message.ErrorMessage != "" {
		bodies[contentCount] = piLiveBody{text: message.ErrorMessage}
	}
	clean, _ := json.Marshal(message)
	return piSessionEntry{Type: "message", Message: clean}, bodies, nil
}

func (p *piLiveOwner) fullMessage(turn *piLiveTurn, raw json.RawMessage, ended bool, delta *piLiveDelta) error {
	entry, bodies, err := liveRenderedMessage(raw)
	if err != nil {
		return err
	}
	seen := map[int]bool{}
	err = renderPiEntry(entry, func(block nativeRenderBlock) error {
		seen[block.index] = true
		cell := p.initializeCell(turn, block.index, block.item.Kind)
		id, order := cell.item.ID, cell.item.OrderKey
		cell.item = block.item
		cell.item.ID, cell.item.OrderKey = id, order
		cell.item.Streaming = !ended
		cell.body, cell.arguments = bodies[block.index].text, bodies[block.index].arguments
		cell.callID = block.callID
		cell.bodyKnown = ended || !turn.partial
		if !cell.bodyKnown {
			cell.item.ContentState = "observed_suffix"
		}
		if cell.callID != "" {
			cell.assistantEnded = ended
			cell.item.BodyState = "deferred"
		}
		return p.keep(turn, block.index, cell, delta)
	})
	if err != nil {
		return err
	}
	for index, id := range turn.blocks {
		if !seen[index] {
			p.drop(id)
			delete(turn.blocks, index)
			delta.removes = append(delta.removes, id)
		}
	}
	if ended {
		for _, id := range turn.blocks {
			cell := p.cells[id]
			if cell.callID == "" {
				p.retired[id] = true
			}
		}
	}
	return nil
}

func (p *piLiveOwner) assistantUpdate(ordinal uint64, raw json.RawMessage, delta *piLiveDelta) error {
	var event struct {
		Type     string `json:"type"`
		Index    int    `json:"contentIndex"`
		Delta    string `json:"delta"`
		Content  string `json:"content"`
		ID       string `json:"id"`
		Name     string `json:"toolName"`
		Redacted bool   `json:"redacted"`
		ToolCall struct {
			ID        string          `json:"id"`
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		} `json:"toolCall"`
	}
	if json.Unmarshal(raw, &event) != nil || event.Index < 0 {
		return HistoryError("source_unavailable")
	}
	if p.assistant == nil {
		p.assistant = p.turn(ordinal, true)
	}
	turn := p.assistant
	kind := "assistant"
	if strings.HasPrefix(event.Type, "thinking_") {
		kind = "reasoning"
	}
	if strings.HasPrefix(event.Type, "toolcall_") {
		kind = "tool"
	}
	cell := p.initializeCell(turn, event.Index, kind)
	switch event.Type {
	case "text_start", "thinking_start":
		cell.body = ""
	case "text_delta", "thinking_delta":
		cell.body += event.Delta
	case "text_end", "thinking_end":
		cell.body = event.Content
	case "toolcall_start":
		cell.bodyKnown = false // an incomplete JSON argument stream is not a full deferred body
		cell.callID = event.ID
		cell.item.ToolName = clipHistoryUTF8(event.Name, 256)
		cell.item.ToolPhase = "pending"
		cell.item.BodyState = "deferred"
	case "toolcall_delta":
		return nil // incomplete JSON is not a complete tool argument body
	case "toolcall_end":
		cell.bodyKnown = !turn.partial
		cell.callID = event.ToolCall.ID
		cell.item.ToolName = clipHistoryUTF8(event.ToolCall.Name, 256)
		cell.arguments = event.ToolCall.Arguments
		cell.item.ToolPhase = "pending"
		cell.item.BodyState = "deferred"
	default:
		return nil
	}
	cell.item.Kind = kind
	cell.item.Redacted = cell.item.Redacted || event.Redacted
	cell.item.Summary = clipHistoryUTF8(cell.body, protocol.ConversationSummaryBytes)
	if kind != "tool" {
		cell.item.BodyState = "complete"
		if len(cell.body) > len(cell.item.Summary) {
			cell.item.BodyState = "deferred"
		}
	}
	return p.keep(turn, event.Index, cell, delta)
}

func (p *piLiveOwner) toolEvent(ordinal uint64, eventType string, raw []byte, delta *piLiveDelta) error {
	var event struct {
		ID     string          `json:"toolCallId"`
		Parent string          `json:"parentToolCallId"`
		Name   string          `json:"toolName"`
		Args   json.RawMessage `json:"args"`
		Result struct {
			Content json.RawMessage `json:"content"`
		} `json:"result"`
		Partial struct {
			Content json.RawMessage `json:"content"`
		} `json:"partialResult"`
		Error bool `json:"isError"`
	}
	if json.Unmarshal(raw, &event) != nil || event.ID == "" {
		return HistoryError("source_unavailable")
	}
	// Pi persists only the parent call. Nested events have no independent history owner.
	if event.Parent != "" {
		return nil
	}
	id := p.tools[event.ID]
	cell, exists := p.cells[id]
	if !exists {
		turn := p.turn(ordinal, true)
		cell = p.initializeCell(turn, 0, "tool")
		cell.callID = event.ID
		cell.assistantEnded, cell.needsPrefix = true, true
		cell.item.ContentState = "observed_suffix"
		// The prefix resolver must prove the actual unique native call owner, not select a similar/recent card.
	}
	if event.Name != "" {
		cell.item.ToolName = clipHistoryUTF8(event.Name, 256)
	}
	if len(event.Args) != 0 {
		cell.arguments = event.Args
	}
	cell.item.Kind = "tool"
	cell.item.ToolID = cell.item.ID
	cell.item.Streaming = false
	cell.item.BodyState = "deferred"
	content := event.Partial.Content
	cell.item.ToolPhase = "running"
	if eventType == "tool_execution_end" {
		content = event.Result.Content
		cell.item.ToolPhase = "succeeded"
		if event.Error {
			cell.item.ToolPhase = "failed"
		}
	}
	if len(content) != 0 {
		output, err := nativeFullText(content)
		if err != nil {
			return err
		}
		cell.output = output
		cell.item.Summary = clipHistoryUTF8(output, protocol.ConversationSummaryBytes)
	}
	if err := p.put(cell); err != nil {
		return err
	}
	p.tools[event.ID] = cell.item.ID
	delta.upserts = append(delta.upserts, cell)
	return nil
}

func (p *piLiveOwner) apply(ordinal uint64, raw []byte) (delta piLiveDelta, err error) {
	defer func() {
		if err != nil {
			p.omitted = true
			p.close()
		}
	}()
	var event struct {
		Type    string          `json:"type"`
		Message json.RawMessage `json:"message"`
		Update  json.RawMessage `json:"assistantMessageEvent"`
	}
	if json.Unmarshal(raw, &event) != nil {
		return delta, HistoryError("source_unavailable")
	}
	switch event.Type {
	case "message_update":
		err = p.assistantUpdate(ordinal, event.Update, &delta)
	case "tool_execution_start", "tool_execution_update", "tool_execution_end":
		err = p.toolEvent(ordinal, event.Type, raw, &delta)
	case "message_start", "message_end":
		var message nativeMessage
		if json.Unmarshal(event.Message, &message) != nil {
			return delta, HistoryError("source_unavailable")
		}
		ended := event.Type == "message_end"
		if message.Role == "toolResult" {
			if !ended {
				return delta, nil
			}
			if message.ToolCallID == "" {
				return delta, HistoryError("source_unavailable")
			}
			id := p.tools[message.ToolCallID]
			cell, known := p.cells[id]
			if !known {
				cell = p.initializeCell(p.turn(ordinal, true), 0, "tool")
				cell.callID, cell.assistantEnded, cell.orphanResult = message.ToolCallID, true, true
				cell.item.ToolName = clipHistoryUTF8(message.ToolName, 256)
				// No execution/start/arguments were observed. Keep the final output for real prefix association.
				cell.item.ContentState = "observed_suffix"
			}
			cell.output, err = nativeFullText(message.Content)
			if err != nil {
				return delta, err
			}
			cell.item.Kind, cell.item.ToolID, cell.item.Streaming, cell.item.BodyState = "tool", cell.item.ID, false, "deferred"
			cell.item.Summary = clipHistoryUTF8(cell.output, protocol.ConversationSummaryBytes)
			cell.item.ToolPhase = "succeeded"
			if message.IsError {
				cell.item.ToolPhase = "failed"
			}
			if err = p.put(cell); err != nil {
				return delta, err
			}
			delta.upserts = append(delta.upserts, cell)
			delete(p.tools, message.ToolCallID)
			if known {
				p.retired[cell.item.ID] = true
			} // orphan stays pending until canonical association/handoff
			return delta, nil
		}
		var slot **piLiveTurn
		switch message.Role {
		case "assistant":
			slot = &p.assistant
		case "user":
			slot = &p.user
		case "custom":
			slot = &p.custom
		default:
			return delta, nil
		}
		if !ended && *slot != nil {
			return delta, HistoryError("source_unavailable")
		}
		if *slot == nil {
			*slot = p.turn(ordinal, ended)
		}
		err = p.fullMessage(*slot, event.Message, ended, &delta)
		if ended {
			*slot = nil
		}
	case "agent_start":
		p.running = true
	case "agent_settled":
		p.running = false
		p.compacting = false
	case "response":
		var state struct {
			Command string `json:"command"`
			Success bool   `json:"success"`
			Data    struct {
				Streaming  *bool `json:"isStreaming"`
				Compacting *bool `json:"isCompacting"`
				Pending    *int  `json:"pendingMessageCount"`
			} `json:"data"`
		}
		if json.Unmarshal(raw, &state) == nil && state.Command == "get_state" && state.Success && state.Data.Streaming != nil && state.Data.Compacting != nil && state.Data.Pending != nil {
			p.running, p.compacting, p.queued = *state.Data.Streaming, *state.Data.Compacting, *state.Data.Pending
			delta.state = &protocol.ConversationLiveState{Running: p.running || p.compacting, Queued: p.queued, Mode: ModeRPC}
		}
	case "compaction_start":
		p.compacting = true
	case "compaction_end":
		p.compacting = false
	case "queue_update":
		p.queued, err = nativeQueuedCount(raw)
		var queue struct {
			Streaming *bool `json:"isStreaming"`
		}
		if json.Unmarshal(raw, &queue) == nil && queue.Streaming != nil {
			p.running = *queue.Streaming
		}
	}
	if event.Type == "agent_start" || event.Type == "agent_settled" || event.Type == "compaction_start" || event.Type == "compaction_end" || event.Type == "queue_update" {
		delta.state = &protocol.ConversationLiveState{Running: p.running || p.compacting, Queued: p.queued, Mode: ModeRPC}
	}
	return delta, err
}
