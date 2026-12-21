package guirpc

// Resolve only real unresolved native calls on the fixed captured branch, not text/time/recent-row guesses.
// @consumes internal/protocol
// @contract
// @pre same-source captured prefix and bounded F active owners whose assistant has ended
// @post a stream-local active tool maps to exactly one native entry/block card, or fails visibly
// @err missing/ambiguous native ownership, deadline and cache exhaustion are local source failures
// @inv completed reused IDs are matched by reverse call/result lifecycles; no all-history identity map

import (
	"context"
	"encoding/json"
	"io"
	"sync"

	"github.com/agentmirror/agentmirror/internal/protocol"
)

type piActiveToolBinding struct {
	item     protocol.ConversationHistoryItem
	location piBodyLocation
	callID   string
}
type piToolBindings struct {
	byOwner map[string]piActiveToolBinding
	budget  *windowCacheBudget
	charged int64
	once    sync.Once
}

func (b *piToolBindings) close() { b.once.Do(func() { b.budget.release(b.charged) }) }

// canonical projects a proved occurrence onto the existing native card. The view must assign a
// combined native-arguments/live-output body reference; reusing the old args-only ref would lose output.
func (b *piToolBindings) canonical(cell piLiveCell) (piLiveCell, error) {
	binding, exists := b.byOwner[cell.item.ID]
	if !exists || cell.callID == "" || binding.callID != cell.callID || cell.item.Kind != "tool" {
		return piLiveCell{}, HistoryError("source_unavailable")
	}
	cell.item.ID, cell.item.ToolID, cell.item.OrderKey = binding.item.ID, binding.item.ID, binding.item.OrderKey
	cell.item.TimestampMS = binding.item.TimestampMS
	if cell.item.ToolName == "" {
		cell.item.ToolName = binding.item.ToolName
	}
	cell.item.BodyRef = ""
	cell.item.BodyState = "deferred"
	return cell, nil
}

func (h *piWindowHistory) bindActiveTools(ctx context.Context, active []piLiveCell) (_ *piToolBindings, err error) {
	if err := h.beginRead(); err != nil {
		return nil, err
	}
	defer h.endRead()
	wanted := map[string]string{}
	for _, cell := range active {
		if cell.callID == "" || !cell.assistantEnded {
			continue
		}
		if owner, exists := wanted[cell.callID]; exists && owner != cell.item.ID {
			return nil, HistoryError("source_unavailable")
		}
		wanted[cell.callID] = cell.item.ID
	}
	bindings := &piToolBindings{byOwner: map[string]piActiveToolBinding{}, budget: h.budget, charged: int64(len(wanted)) * 2048}
	if !h.budget.reserve(bindings.charged) {
		return nil, HistoryError("too_large")
	}
	defer func() {
		if err != nil {
			bindings.close()
		}
	}()
	if len(wanted) == 0 {
		return bindings, nil
	}
	h.mu.Lock()
	if h.closed || h.pages[h.initial] == nil {
		h.mu.Unlock()
		return nil, HistoryError("stale_view")
	}
	position := h.pages[h.initial].position // read-only native walk; no copied/mutated pending-result map
	h.mu.Unlock()
	results := map[string]int{}
	for {
		entry, location, next, readErr := h.next(ctx, position)
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return nil, readErr
		}
		position = next
		if entry.Type != "message" {
			continue
		}
		var message nativeMessage
		if json.Unmarshal(entry.Message, &message) != nil {
			return nil, HistoryError("source_unavailable")
		}
		if message.Role == "toolResult" {
			if _, tracked := wanted[message.ToolCallID]; tracked {
				results[message.ToolCallID]++
			}
			continue
		}
		if message.Role != "assistant" {
			continue
		}
		var matching []nativeRenderBlock
		if renderPiEntry(entry, func(block nativeRenderBlock) error {
			if _, tracked := wanted[block.callID]; tracked {
				matching = append(matching, block)
			}
			return nil
		}) != nil {
			return nil, HistoryError("source_unavailable")
		}
		for i := len(matching) - 1; i >= 0; i-- {
			block := matching[i]
			if results[block.callID] > 0 {
				results[block.callID]--
				continue
			}
			owner := wanted[block.callID]
			if _, duplicate := bindings.byOwner[owner]; duplicate {
				return nil, HistoryError("source_unavailable")
			}
			item := h.item(entry, location, block, nil)
			location.Index = block.index
			bindings.byOwner[owner] = piActiveToolBinding{item: item, location: location, callID: block.callID}
		}
	}
	if len(bindings.byOwner) != len(wanted) {
		return nil, HistoryError("source_unavailable")
	}
	return bindings, nil
}
