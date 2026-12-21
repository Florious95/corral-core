package api

// HTTP history never enters the WS writer, native command queue or connection cancellation tree.
// @consumes internal/guirpc
// @consumes internal/protocol
// @contract
// @pre paired Bearer principal, current ref/view lease and real negotiated window producer
// @post bounded on-demand initial/page/body response; source checks bracket independent IO
// @err closed local error codes only; no page failure closes a healthy WS or approves/replays input
// @inv global4, per-view one page plus one body; request4KiB and total10s/15s; no idle poll

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/agentmirror/agentmirror/internal/guirpc"
	"github.com/agentmirror/agentmirror/internal/protocol"
)

type conversationWindowLease struct {
	owner              *wsConn
	sub                *conversationSub
	window             guirpc.ConversationWindow
	meta               guirpc.WindowReady
	principal          [32]byte
	expires            time.Time // conversationViewsMu
	pageBusy, bodyBusy atomic.Bool
	expired            atomic.Bool
	closeOnce          sync.Once
}

func (l *conversationWindowLease) close() { l.closeOnce.Do(l.window.Close) }
func (s *Server) windowedAvailable() bool {
	_, ok := s.conversations.(guirpc.WindowTransport)
	return ok
}
func (s *Server) liveRangeAvailable() bool {
	support, ok := s.conversations.(guirpc.LiveRangeSupport)
	return s.windowedAvailable() && ok && support.SupportsLiveRange()
}
func (l *conversationWindowLease) valid() bool {
	if l.expired.Load() || l.owner.ctx.Err() != nil || l.sub.ctx.Err() != nil {
		return false
	}
	l.owner.convMu.Lock()
	current := l.owner.convSubs[l.sub.ref] == l.sub
	l.owner.convMu.Unlock()
	return current && l.window.Valid()
}
func (s *Server) registerConversationWindow(l *conversationWindowLease) {
	s.conversationViewsMu.Lock()
	defer s.conversationViewsMu.Unlock()
	l.expires = time.Now().Add(10 * time.Minute)
	s.conversationViews[l.sub.viewID] = l
}
func (s *Server) unregisterConversationWindow(view string) {
	if view == "" {
		return
	}
	s.conversationViewsMu.Lock()
	lease := s.conversationViews[view]
	delete(s.conversationViews, view)
	s.conversationViewsMu.Unlock()
	if lease != nil {
		lease.close()
	}
}
func (s *Server) historyLease(view string, principal [32]byte) (*conversationWindowLease, bool) {
	now := time.Now()
	var retired []*conversationWindowLease
	expired := false
	s.conversationViewsMu.Lock()
	for id, l := range s.conversationViews {
		if !now.Before(l.expires) {
			delete(s.conversationViews, id)
			l.expired.Store(true)
			retired = append(retired, l)
			expired = expired || id == view
		}
	}
	lease := s.conversationViews[view]
	if lease != nil && subtle.ConstantTimeCompare(principal[:], lease.principal[:]) == 1 {
		lease.expires = now.Add(10 * time.Minute)
	}
	s.conversationViewsMu.Unlock()
	for _, l := range retired {
		l.close()
	} // only observer/cursor resources, never the native producer
	return lease, expired
}

func writeHistoryError(w http.ResponseWriter, status int, request protocol.ConversationHistoryRequest, code string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "private, no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(struct {
		RequestID string `json:"request_id"`
		ViewID    string `json:"view_id"`
		Error     string `json:"error"`
	}{request.RequestID, request.ViewID, code})
}
func historyErrorCode(err error) string {
	if errors.Is(err, context.DeadlineExceeded) {
		return "deadline"
	}
	if errors.Is(err, context.Canceled) {
		return "cancelled"
	}
	var local guirpc.HistoryError
	if errors.As(err, &local) {
		switch local {
		case "stale_view", "cursor_expired", "source_unavailable", "deadline", "too_large", "cancelled", "stale_range", "range_changed", "range_unavailable":
			return string(local)
		}
	}
	return "source_unavailable"
}
func (s *Server) serveConversationHistory(w http.ResponseWriter, r *http.Request) {
	started := time.Now()
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeHistoryError(w, http.StatusMethodNotAllowed, protocol.ConversationHistoryRequest{}, "invalid_request")
		return
	}
	decodeCtx, cancelDecode := context.WithDeadline(r.Context(), started.Add(10*time.Second))
	defer cancelDecode()
	token, reason := uploadBearerToken(r)
	if reason != "" || !s.tokenValidator.ValidateToken(decodeCtx, token) {
		writeHistoryError(w, http.StatusUnauthorized, protocol.ConversationHistoryRequest{}, "unauthorized")
		return
	}
	select {
	case s.historySlots <- struct{}{}:
		defer func() { <-s.historySlots }()
	default:
		writeHistoryError(w, http.StatusTooManyRequests, protocol.ConversationHistoryRequest{}, "busy")
		return
	}
	defer r.Body.Close()
	stopBody := context.AfterFunc(decodeCtx, func() { _ = r.Body.Close() })
	defer stopBody()
	reader := http.MaxBytesReader(w, r.Body, protocol.ConversationHistoryRequestBytes)
	decoder := json.NewDecoder(reader)
	decoder.DisallowUnknownFields()
	var request protocol.ConversationHistoryRequest
	if decoder.Decode(&request) != nil || decoder.Decode(new(any)) != io.EOF || request.Validate() != nil {
		code := "invalid_request"
		status := http.StatusBadRequest
		if decodeCtx.Err() != nil {
			code = historyErrorCode(decodeCtx.Err())
			status = http.StatusRequestTimeout
		}
		writeHistoryError(w, status, protocol.ConversationHistoryRequest{}, code)
		return
	}
	stopBody()
	cancelDecode()
	duration := 10 * time.Second
	if request.Op == "body" {
		duration = 15 * time.Second
	}
	ctx, cancel := context.WithDeadline(r.Context(), started.Add(duration))
	defer cancel()
	_ = http.NewResponseController(w).SetWriteDeadline(started.Add(duration))
	defer http.NewResponseController(w).SetWriteDeadline(time.Time{})
	principal := sha256.Sum256([]byte(token))
	lease, expired := s.historyLease(request.ViewID, principal)
	if expired {
		writeHistoryError(w, http.StatusGone, request, "cursor_expired")
		return
	}
	if lease == nil || lease.sub.ref != request.Ref || !lease.valid() {
		writeHistoryError(w, http.StatusConflict, request, "stale_view")
		return
	}
	if subtle.ConstantTimeCompare(principal[:], lease.principal[:]) != 1 {
		writeHistoryError(w, http.StatusConflict, request, "stale_view")
		return
	}
	busy := &lease.pageBusy
	if request.Op == "body" {
		busy = &lease.bodyBusy
	}
	if !busy.CompareAndSwap(false, true) {
		writeHistoryError(w, http.StatusTooManyRequests, request, "busy")
		return
	}
	defer busy.Store(false)
	if request.Op == "live_range" {
		s.serveConversationLiveRange(w, ctx, request, lease)
		return
	}
	page, err := lease.window.History(ctx, request)
	if err != nil {
		writeHistoryError(w, http.StatusConflict, request, historyErrorCode(err))
		return
	}
	if ctx.Err() != nil {
		writeHistoryError(w, http.StatusRequestTimeout, request, historyErrorCode(ctx.Err()))
		return
	}
	if !lease.valid() || page.ViewID != request.ViewID || page.SourceEpoch != lease.meta.SourceEpoch || page.SnapshotSeq != lease.meta.SnapshotSeq {
		writeHistoryError(w, http.StatusConflict, request, "stale_view")
		return
	}
	page.RequestID = request.RequestID
	limit, count := protocol.ConversationPageBytes, protocol.ConversationPageItems
	if request.Op == "initial" {
		limit, count = protocol.ConversationInitialBytes, protocol.ConversationInitialItems
	}
	if request.Op == "body" {
		limit, count = protocol.ConversationBodyBytes, 0
	}
	valid := len(page.Items) <= count
	for _, item := range page.Items {
		valid = valid && item.ID != "" && item.OrderKey != "" && item.Revision <= page.SnapshotSeq && len(item.Summary) <= protocol.ConversationSummaryBytes && utf8.ValidString(item.Summary)
	}
	encoded, err := json.Marshal(page)
	if err != nil || !valid || len(encoded) > limit {
		writeHistoryError(w, http.StatusUnprocessableEntity, request, "too_large")
		return
	}
	// Recheck after encoding too: an unsubscribe/source reset cannot adopt a late page.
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
