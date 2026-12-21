package protocol

// Windowed GUI history is bounded HTTP data, independent of the live WS commit watermark.
// @contract
// @pre both peers echo ConversationWindowCapability and Ready supplies the current view/source
// @post history pages are self-contained render items; live batches have explicit contiguous commits
// @err stale views/cursors and oversize/unsupported sources fail locally without closing the WS
// @inv no host file path, raw giant native message or legacy replay in windowed frames

import "fmt"

// ConversationWindowCapability enables bounded history and explicit live credit.
const ConversationWindowCapability = "conversation_window_v1"

// ConversationLiveRangeCapability enables same-view bounded committed range recovery.
const ConversationLiveRangeCapability = "conversation_live_range_v1"

// ConversationUpdate and ConversationApplied are the two windowed live frame kinds.
const (
	TypeConversationUpdate  FrameType = "conversation_update"
	TypeConversationApplied FrameType = "conversation_applied"
	TypeConversationResync  FrameType = "conversation_resync"
)

// Window protocol budgets apply to complete encoded UTF-8 envelopes, not String/heap estimates.
const (
	ConversationInitialItems        = 40
	ConversationInitialBytes        = 64 << 10
	ConversationPageItems           = 80
	ConversationPageBytes           = 128 << 10
	ConversationSummaryBytes        = 1024
	ConversationBodyBytes           = 32 << 10
	ConversationLiveBytes           = 16 << 10
	ConversationHistoryRequestBytes = 4 << 10
	ConversationLiveCreditBytes     = 64 << 10
)

// ConversationHistoryItem is one independently renderable, stable item, never a whole native turn.
// Text over Summary's limit remains reachable only through the authorized deferred body reference.
type ConversationHistoryItem struct {
	ID           string `json:"id"`
	Revision     uint64 `json:"revision"`
	OrderKey     string `json:"order_key"`
	Kind         string `json:"kind"`
	Summary      string `json:"summary"`
	BodyRef      string `json:"body_ref,omitempty"`
	BodyState    string `json:"body_state"`
	ContentState string `json:"content_state,omitempty"` // complete or observed_suffix; never invent a missing cold-attach prefix
	TimestampMS  int64  `json:"timestamp_ms,omitempty"`
	Streaming    bool   `json:"streaming,omitempty"`
	ToolID       string `json:"tool_id,omitempty"`
	ToolName     string `json:"tool_name,omitempty"`
	ToolPhase    string `json:"tool_phase,omitempty"`
	ImageCount   int    `json:"image_count,omitempty"`
	Redacted     bool   `json:"redacted,omitempty"`
}

// ConversationHistoryRequest selects a same-origin authorized page/body, not a client-supplied URL.
type ConversationHistoryRequest struct {
	Ref        string  `json:"ref"`
	ViewID     string  `json:"view_id"`
	RequestID  string  `json:"request_id"`
	Op         string  `json:"op"`
	Cursor     string  `json:"cursor"`
	BodyRef    string  `json:"body_ref,omitempty"`
	FromOrder  *string `json:"from_order,omitempty"`
	ToOrder    *string `json:"to_order,omitempty"`
	AppliedSeq *uint64 `json:"applied_seq,omitempty"`
}

// ConversationHistoryPage never advances applied live sequence or mutates current run/permission state.
type ConversationHistoryPage struct {
	RequestID      string                    `json:"request_id"`
	ViewID         string                    `json:"view_id"`
	SourceEpoch    string                    `json:"source_epoch"`
	SnapshotSeq    uint64                    `json:"snapshot_seq"`
	Items          []ConversationHistoryItem `json:"items"`
	BeforeCursor   string                    `json:"before_cursor,omitempty"`
	AfterCursor    string                    `json:"after_cursor,omitempty"`
	HasMoreBefore  bool                      `json:"has_more_before"`
	HasMoreAfter   bool                      `json:"has_more_after"`
	HistorySupport string                    `json:"history_support"`
	SourceOmitted  bool                      `json:"source_omitted"`
	BodyRef        string                    `json:"body_ref,omitempty"`
	Body           string                    `json:"body,omitempty"`
	BodyCursor     string                    `json:"body_cursor,omitempty"`
	BodyComplete   bool                      `json:"body_complete,omitempty"`
}

// ConversationRangeRecord is either one committed item or one ordered removal, never an H page.
type ConversationRangeRecord struct {
	Item      *ConversationHistoryItem `json:"item,omitempty"`
	RemovedID string                   `json:"removed_id,omitempty"`
	OrderKey  string                   `json:"order_key,omitempty"`
	Revision  uint64                   `json:"revision,omitempty"`
}

// ConversationLiveRangePage proves post-H changes in a half-open interval at ReadSeq, not Applied.
type ConversationLiveRangePage struct {
	RequestID       string                    `json:"request_id"`
	ViewID          string                    `json:"view_id"`
	SourceEpoch     string                    `json:"source_epoch"`
	BaseSnapshotSeq uint64                    `json:"base_snapshot_seq"`
	ReadSeq         uint64                    `json:"read_seq"`
	CoveredFrom     string                    `json:"covered_from"`
	CoveredTo       string                    `json:"covered_to"`
	Records         []ConversationRangeRecord `json:"records"`
	More            bool                      `json:"more"`
	NextCursor      string                    `json:"next_cursor,omitempty"`
	HistorySupport  string                    `json:"history_support"`
	SourceOmitted   bool                      `json:"source_omitted"`
}

// ConversationUpdate is an atomic live projection commit. State is small authoritative control state.
type ConversationUpdate struct {
	Ref         string                    `json:"ref"`
	ViewID      string                    `json:"view_id"`
	SourceEpoch string                    `json:"source_epoch"`
	BaseSeq     uint64                    `json:"base_seq"`
	CommitSeq   uint64                    `json:"commit_seq"`
	Upserts     []ConversationHistoryItem `json:"upserts"`
	Removes     []string                  `json:"removes"`
	State       *ConversationLiveState    `json:"state,omitempty"`
}

// ConversationLiveState contains current small run state only, never historical native payloads.
type ConversationLiveState struct {
	Running bool   `json:"running"`
	Queued  int    `json:"queued"`
	Mode    string `json:"mode"`
}

// ConversationApplied acknowledges only a completely adopted batch and releases its byte credit.
type ConversationApplied struct {
	Ref         string `json:"ref"`
	ViewID      string `json:"view_id"`
	SourceEpoch string `json:"source_epoch"`
	CommitSeq   uint64 `json:"commit_seq"`
}

// ConversationResync asks only this view to acquire a fresh small window; it never requests WS reconnect.
type ConversationResync struct {
	Ref         string `json:"ref"`
	ViewID      string `json:"view_id"`
	SourceEpoch string `json:"source_epoch"`
	Reason      string `json:"reason"`
}

func (ConversationResync) FrameType() FrameType { return TypeConversationResync }
func (r ConversationResync) Validate() error {
	if r.Ref == "" || r.ViewID == "" || r.SourceEpoch == "" {
		return fmt.Errorf("%w: incomplete view resync", ErrInvalidField)
	}
	switch r.Reason {
	case "credit_exhausted", "gap", "source_changed", "source_unavailable", "cursor_expired":
		return nil
	}
	return fmt.Errorf("%w: invalid view resync reason", ErrInvalidField)
}

func (ConversationUpdate) FrameType() FrameType  { return TypeConversationUpdate }
func (ConversationApplied) FrameType() FrameType { return TypeConversationApplied }

func (u ConversationUpdate) Validate() error {
	if u.Ref == "" || u.ViewID == "" || u.SourceEpoch == "" || u.CommitSeq <= u.BaseSeq {
		return fmt.Errorf("%w: invalid windowed live commit", ErrInvalidField)
	}
	return nil
}
func (a ConversationApplied) Validate() error {
	if a.Ref == "" || a.ViewID == "" || a.SourceEpoch == "" {
		return fmt.Errorf("%w: invalid windowed applied watermark", ErrInvalidField)
	}
	return nil
}
func (r ConversationHistoryRequest) Validate() error {
	if r.Ref == "" || r.ViewID == "" || r.RequestID == "" || len(r.RequestID) > 64 || r.Cursor == "" {
		return fmt.Errorf("%w: invalid history scope", ErrInvalidField)
	}
	if r.Op != "live_range" && (r.FromOrder != nil || r.ToOrder != nil || r.AppliedSeq != nil) {
		return fmt.Errorf("%w: range fields outside live_range", ErrInvalidField)
	}
	switch r.Op {
	case "live_range":
		if r.BodyRef != "" || r.AppliedSeq == nil || r.FromOrder != nil && len(*r.FromOrder) > 1024 || r.ToOrder != nil && len(*r.ToOrder) > 1024 || r.FromOrder != nil && r.ToOrder != nil && *r.FromOrder != "" && *r.ToOrder != "" && *r.FromOrder >= *r.ToOrder {
			return fmt.Errorf("%w: invalid live range", ErrInvalidField)
		}
	case "initial", "before", "after":
		if r.BodyRef != "" {
			return fmt.Errorf("%w: body reference outside body operation", ErrInvalidField)
		}
	case "body":
		if r.BodyRef == "" {
			return fmt.Errorf("%w: missing body reference", ErrInvalidField)
		}
	default:
		return fmt.Errorf("%w: unsupported history operation", ErrInvalidField)
	}
	return nil
}
