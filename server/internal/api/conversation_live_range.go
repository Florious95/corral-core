package api

// Live range has its own validator: read_seq is a coverage cut, never an H page or client Applied.
// @consumes internal/guirpc
// @consumes internal/protocol
// @contract
// @pre authenticated current lease, echoed live-range capability and actual producer implementation
// @post bounded same-H ordered changes/coverage; captured bytes stay charged through HTTP write
// @err range failures remain local; no healthy WS/native/input owner is retired
// @inv shared page slot/deadline; <=80 records and128KiB; no history/live watermarks changed

import (
	"context"
	"encoding/json"
	"net/http"
	"unicode/utf8"

	"github.com/agentmirror/agentmirror/internal/guirpc"
	"github.com/agentmirror/agentmirror/internal/protocol"
)

func (s *Server) serveConversationLiveRange(w http.ResponseWriter, ctx context.Context, request protocol.ConversationHistoryRequest, lease *conversationWindowLease) {
	producer, ok := lease.window.(guirpc.LiveRangeWindow)
	if !ok || !lease.owner.conversationRangeCap.Load() || !lease.meta.LiveRange {
		writeHistoryError(w, http.StatusConflict, request, "range_unavailable")
		return
	}
	result, err := producer.LiveRange(ctx, request)
	if result != nil {
		defer result.Close()
	}
	if err != nil || result == nil {
		writeHistoryError(w, http.StatusConflict, request, historyErrorCode(err))
		return
	}
	page := result.Page
	valid := page.RequestID == request.RequestID && page.ViewID == request.ViewID && page.SourceEpoch == lease.meta.SourceEpoch && page.BaseSnapshotSeq == lease.meta.SnapshotSeq && request.AppliedSeq != nil && page.ReadSeq >= *request.AppliedSeq && len(page.Records) <= protocol.ConversationPageItems
	last := ""
	for _, record := range page.Records {
		id, order, revision := record.RemovedID, record.OrderKey, record.Revision
		if record.Item != nil {
			item := record.Item
			valid = valid && id == "" && order == "" && record.Revision == 0 && len(item.Summary) <= protocol.ConversationSummaryBytes && utf8.ValidString(item.Summary)
			id, order, revision = item.ID, item.OrderKey, item.Revision
		}
		valid = valid && id != "" && len(id) <= 1024 && order != "" && len(order) <= 1024 && (last == "" || last < order) && revision <= page.ReadSeq && (page.CoveredFrom == "" || order >= page.CoveredFrom) && (page.CoveredTo == "" || order < page.CoveredTo)
		last = order
	}
	valid = valid && (page.CoveredFrom == "" || page.CoveredTo == "" || page.CoveredFrom < page.CoveredTo) && (page.More == (page.NextCursor != ""))
	if page.More {
		valid = valid && page.CoveredTo != ""
	}
	encoded, encodeErr := json.Marshal(page)
	if !valid || encodeErr != nil || len(encoded) > protocol.ConversationPageBytes {
		writeHistoryError(w, http.StatusUnprocessableEntity, request, "range_changed")
		return
	}
	if ctx.Err() != nil {
		writeHistoryError(w, http.StatusRequestTimeout, request, historyErrorCode(ctx.Err()))
		return
	}
	if !lease.valid() {
		writeHistoryError(w, http.StatusConflict, request, "stale_view")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(encoded)
}
