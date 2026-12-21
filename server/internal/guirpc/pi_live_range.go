package guirpc

// Range recovery reads the committed ordered index, never desired/native history.
// @consumes internal/protocol
// @contract
// @pre same view/source, negotiated support and signed same-interval cursor
// @post <=80 changes plus actual half-open coverage at C; no live Applied or native IO
// @err stale_range/range_changed/range_unavailable remain local HTTP outcomes
// @inv seek+81 copies under source lock; encoding off-lock; index/tombstones/inflight share64MiB

import (
	"context"
	"encoding/json"
	"sync"

	"github.com/agentmirror/agentmirror/internal/protocol"
	"github.com/google/btree"
)

// LiveRangeSupport is an explicit producer capability, independent of legacy WindowTransport.
type LiveRangeSupport interface{ SupportsLiveRange() bool }

// LiveRangeWindow supplies committed diffs without reopening the view or changing H.
type LiveRangeWindow interface {
	LiveRange(context.Context, protocol.ConversationHistoryRequest) (*LiveRangeResult, error)
}

// LiveRangeResult owns its captured immutable records until the HTTP writer releases it.
type LiveRangeResult struct {
	Page    protocol.ConversationLiveRangePage
	once    sync.Once
	release func()
}

// Close releases captured bytes exactly once, including cancelled/failed HTTP writes.
func (r *LiveRangeResult) Close() {
	if r != nil {
		r.once.Do(func() {
			if r.release != nil {
				r.release()
			}
		})
	}
}

// SupportsLiveRange advertises the implemented Pi committed-index adapter only.
func (m *Manager) SupportsLiveRange() bool { return true }

type publishedRangeEntry struct {
	item    protocol.ConversationHistoryItem
	removed bool
}

func (e *publishedRangeEntry) Less(other btree.Item) bool {
	o := other.(*publishedRangeEntry)
	if e.item.OrderKey == o.item.OrderKey {
		return e.item.ID < o.item.ID
	}
	return e.item.OrderKey < o.item.OrderKey
}
func (e *publishedRangeEntry) charge() int64 {
	return int64(len(e.item.ID) + len(e.item.OrderKey) + 256)
}

type publishedRangeIndex struct {
	tree    *btree.BTree
	byID    map[string]*publishedRangeEntry
	charged int64
}

func (p *publishedRangeIndex) prepare(v *piSourceWindow, cells []piLiveCell, removes []string, seq uint64) ([]*publishedRangeEntry, int64, error) {
	entries := make([]*publishedRangeEntry, 0, len(cells)+len(removes))
	for _, cell := range cells {
		entries = append(entries, &publishedRangeEntry{item: cell.item})
	}
	for _, id := range removes {
		old, ok := v.published[id]
		if !ok {
			old, ok = v.frozen[id]
		}
		order := old.item.OrderKey
		if entry := p.byID[id]; entry != nil {
			order = entry.item.OrderKey
			ok = true
		}
		if ok {
			entries = append(entries, &publishedRangeEntry{item: protocol.ConversationHistoryItem{ID: id, OrderKey: order, Revision: seq}, removed: true})
		}
	}
	cost := int64(0)
	if len(entries) > 0 && p.tree == nil {
		cost = 512
	}
	seen := map[string]bool{}
	for _, e := range entries {
		if seen[e.item.ID] {
			return nil, 0, HistoryError("range_unavailable")
		}
		seen[e.item.ID] = true
		cost += e.charge()
		if old := p.byID[e.item.ID]; old != nil {
			if old.item.OrderKey != e.item.OrderKey {
				return nil, 0, HistoryError("range_unavailable")
			}
			cost -= old.charge()
		} else if old, ok := v.frozen[e.item.ID]; ok && old.item.OrderKey != e.item.OrderKey {
			return nil, 0, HistoryError("range_unavailable")
		}
	}
	return entries, cost, nil
}
func (p *publishedRangeIndex) apply(entries []*publishedRangeEntry, cost int64) {
	if len(entries) > 0 && p.tree == nil {
		p.tree = btree.New(16)
		p.byID = map[string]*publishedRangeEntry{}
	}
	for _, e := range entries {
		if old := p.byID[e.item.ID]; old != nil {
			p.tree.Delete(old)
		}
		p.byID[e.item.ID] = e
		p.tree.ReplaceOrInsert(e)
	}
	p.charged += cost
}

type liveRangeCursor struct {
	From string `json:"from"`
	To   string `json:"to"`
	Next string `json:"next"`
}

func rangeBound(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

// LiveRange captures one published cut; returned ownership includes encoding and the actual HTTP write.
func (v *piSourceWindow) LiveRange(ctx context.Context, request protocol.ConversationHistoryRequest) (result *LiveRangeResult, err error) {
	s := v.source
	s.mu.Lock()
	if ctx.Err() != nil {
		s.mu.Unlock()
		return nil, historyContextError(ctx.Err())
	}
	if !s.validLocked() || v.closed || v.failure != "" || !v.sealed || request.ViewID != v.view {
		s.mu.Unlock()
		return nil, HistoryError("stale_view")
	}
	if request.AppliedSeq == nil || *request.AppliedSeq > v.sent {
		s.mu.Unlock()
		return nil, HistoryError("range_changed")
	}
	cursor := liveRangeCursor{From: rangeBound(request.FromOrder), To: rangeBound(request.ToOrder)}
	from := cursor.From
	if request.Cursor != v.history.initial {
		if v.history.verifyToken("range", request.Cursor, &cursor) != nil || cursor.From != rangeBound(request.FromOrder) || cursor.To != rangeBound(request.ToOrder) || cursor.Next == "" {
			s.mu.Unlock()
			return nil, HistoryError("stale_range")
		}
		from = cursor.Next
	}
	captured := make([]*publishedRangeEntry, 0, protocol.ConversationPageItems+1)
	charge := int64(512)
	if v.liveIndex.tree != nil {
		visit := func(raw btree.Item) bool {
			e := raw.(*publishedRangeEntry)
			if cursor.To != "" && e.item.OrderKey >= cursor.To {
				return false
			}
			captured = append(captured, e)
			// Each upsert already fit a complete16KiB WS envelope. This conservative lease
			// retains its DTO strings after an overwrite; it never retains a raw body.
			if e.removed {
				charge += 3 << 10
			} else {
				charge += 17 << 10
			}
			return len(captured) <= protocol.ConversationPageItems
		}
		if from == "" {
			v.liveIndex.tree.Ascend(visit)
		} else {
			v.liveIndex.tree.AscendGreaterOrEqual(&publishedRangeEntry{item: protocol.ConversationHistoryItem{OrderKey: from}}, visit)
		}
	}
	if !s.budget.reserve(charge) {
		s.mu.Unlock()
		return nil, HistoryError("range_unavailable")
	}
	C := v.sent
	base := protocol.ConversationLiveRangePage{RequestID: request.RequestID, ViewID: v.view, SourceEpoch: v.meta.SourceEpoch, BaseSnapshotSeq: v.meta.SnapshotSeq, ReadSeq: C, CoveredFrom: from, CoveredTo: cursor.To, HistorySupport: v.meta.HistorySupport, SourceOmitted: v.meta.SourceOmitted}
	s.mu.Unlock()
	result = &LiveRangeResult{release: func() { s.budget.release(charge) }}
	defer func() {
		if err != nil {
			result.Close()
			result = nil
		}
	}()
	count := len(captured)
	if count > protocol.ConversationPageItems {
		count = protocol.ConversationPageItems
	}
	for {
		page := base
		page.Records = make([]protocol.ConversationRangeRecord, 0, count)
		for _, e := range captured[:count] {
			if e.removed {
				page.Records = append(page.Records, protocol.ConversationRangeRecord{RemovedID: e.item.ID, OrderKey: e.item.OrderKey, Revision: e.item.Revision})
			} else {
				item := e.item
				page.Records = append(page.Records, protocol.ConversationRangeRecord{Item: &item})
			}
		}
		if count < len(captured) {
			page.More = true
			page.CoveredTo = captured[count].item.OrderKey
			next := cursor
			next.Next = page.CoveredTo
			page.NextCursor = v.history.signToken("range", next)
		}
		encoded, encodeErr := json.Marshal(page)
		if encodeErr == nil && len(encoded) <= protocol.ConversationPageBytes {
			result.Page = page
			break
		}
		if count <= 1 {
			return result, HistoryError("too_large")
		}
		count /= 2
	}
	if ctx.Err() != nil {
		return result, historyContextError(ctx.Err())
	}
	return result, nil
}
