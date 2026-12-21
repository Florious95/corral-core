package guirpc

// An H snapshot combines the actual fixed native prefix with its immutable captured live suffix.
// @consumes internal/protocol
// @contract
// @pre native/tool ownership prepared off-lock, no exposed reader; H is the view projection commit
// @post a single cursor walks the suffix THEN native parents, without skipping displaced prefix items
// @err stale/already-sealed/busy source and invalid/oversize metadata fail locally before publication
// @inv sealed rows/overrides are copied immutable values, source cache charged, history revisions never exceed H

import (
	"unicode/utf8"

	"github.com/agentmirror/agentmirror/internal/protocol"
)

func historyItemCharge(item protocol.ConversationHistoryItem) int64 {
	return int64(len(item.ID) + len(item.OrderKey) + len(item.Kind) + len(item.Summary) + len(item.BodyRef) + len(item.BodyState) + len(item.ContentState) + len(item.ToolID) + len(item.ToolName) + len(item.ToolPhase) + 512)
}
func validCapturedItem(item protocol.ConversationHistoryItem) bool {
	return item.ID != "" && item.OrderKey != "" && len(item.Summary) <= protocol.ConversationSummaryBytes && utf8.ValidString(item.Summary)
}
func (h *piWindowHistory) sealWindow(snapshot uint64, head []protocol.ConversationHistoryItem, overrides map[string]protocol.ConversationHistoryItem) error {
	charge := int64(0)
	for index, item := range head {
		if !validCapturedItem(item) || index > 0 && head[index-1].OrderKey >= item.OrderKey {
			return HistoryError("source_unavailable")
		}
		charge += historyItemCharge(item)
	}
	for id, item := range overrides {
		if !validCapturedItem(item) || item.ID != id || item.Kind != "tool" || item.ToolID != id {
			return HistoryError("source_unavailable")
		}
		charge += historyItemCharge(item) + int64(len(id))
	}
	if !h.budget.reserve(charge) {
		return HistoryError("too_large")
	}
	copied := append([]protocol.ConversationHistoryItem(nil), head...)
	seen := make(map[string]bool, len(copied))
	for i := range copied {
		if seen[copied[i].ID] {
			h.budget.release(charge)
			return HistoryError("source_unavailable")
		}
		seen[copied[i].ID] = true
		copied[i].Revision = snapshot
	}
	toolOverrides := make(map[string]protocol.ConversationHistoryItem, len(overrides))
	for id, item := range overrides {
		if seen[id] {
			h.budget.release(charge)
			return HistoryError("source_unavailable")
		}
		item.Revision = snapshot
		toolOverrides[id] = item
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed || h.sealed || h.readers != 0 || h.pages[h.initial] == nil {
		h.budget.release(charge)
		return HistoryError("stale_view")
	}
	h.snapshot = snapshot
	h.head = copied
	h.overrides = toolOverrides
	h.sealed = true
	h.charged += charge
	h.pages[h.initial].position.headEnd = len(copied)
	return nil
}
