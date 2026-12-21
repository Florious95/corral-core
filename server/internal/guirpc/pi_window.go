package guirpc

// A native fixed prefix and charged typed suffix share one view; history H never acknowledges live.
// @consumes internal/protocol
// @contract
// @pre actual same-source capture/freezer and fixed native branch; source observer owns ingress
// @post initial H is immutable, later atomic <=16KiB commits have stable IDs and explicit Applied
// @err stale source/cache/ownership loss requests local resync; HTTP failure cannot cancel native input
// @inv no legacy replay, text matching, raw native body on WS, file IO under source lock or input resend

import (
	"context"
	"encoding/json"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/agentmirror/agentmirror/internal/protocol"
)

type piSourceWindow struct {
	source          *piWindowSource
	ref, view       string
	stream          string
	wake            chan struct{}
	history         *piWindowHistory
	meta            WindowReady // immutable after preparation
	cut             piWindowCut
	captured        bool
	sealed          bool
	closed          bool
	failure         string
	version         uint64
	sent, applied   uint64
	state           protocol.ConversationLiveState
	stateDirty      bool
	liveIndex       publishedRangeIndex
	desired         map[string]piLiveCell // stream-local owner -> newest typed source cell
	published       map[string]piLiveCell // canonical ID -> last delivered body; never replaced by uncommitted ingress
	frozen          map[string]piLiveCell // canonical ID -> immutable H body, pinned for history
	dirty           map[string]bool
	needsAlias      map[string]bool
	bindings        *piToolBindings
	arguments       map[string]json.RawMessage
	controls        []json.RawMessage
	controlBytes    int
	commands        map[string]bool
	onClose         func()
	resolverCtx     context.Context
	resolverCancel  context.CancelFunc
	resolving       bool
	resolverWorkers sync.WaitGroup // optional off-reader join; Close cancels without waiting on IO
}

type piLiveReference struct {
	ID       string `json:"id"`
	Revision uint64 `json:"revision"`
}

func (s *piWindowSource) newView(ref, view, stream string, onClose func()) (*piSourceWindow, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.validLocked() || len(s.views) >= 64 {
		return nil, HistoryError("source_unavailable")
	}
	v := &piSourceWindow{source: s, ref: ref, view: view, stream: stream, wake: make(chan struct{}, 1),
		desired: map[string]piLiveCell{}, published: map[string]piLiveCell{}, frozen: map[string]piLiveCell{},
		dirty: map[string]bool{}, needsAlias: map[string]bool{}, arguments: map[string]json.RawMessage{},
		commands: map[string]bool{}, bindings: &piToolBindings{byOwner: map[string]piActiveToolBinding{}, budget: s.budget}, onClose: onClose}
	v.resolverCtx, v.resolverCancel = context.WithCancel(context.Background())
	s.views[v] = struct{}{}
	return v, nil
}

// resolveAliases scans the fixed branch off-lock. A second owner cannot reuse an already-bound card.
func (v *piSourceWindow) resolveAliases(parent context.Context) error {
	ctx, cancel := context.WithTimeout(parent, switchReplyTimeout)
	defer cancel()
	if err := v.history.beginRead(); err != nil {
		return err
	}
	defer v.history.endRead()
	if err := v.source.budget.acquireResolver(ctx); err != nil {
		return err
	}
	defer v.source.budget.releaseResolver()
	for {
		s := v.source
		s.mu.Lock()
		if !s.validLocked() || v.closed || v.failure != "" {
			s.mu.Unlock()
			return HistoryError("stale_view")
		}
		var pending []piLiveCell
		for id := range v.needsAlias {
			if _, known := v.bindings.byOwner[id]; !known {
				if cell, exists := v.desired[id]; exists {
					pending = append(pending, cell)
				}
			}
		}
		s.mu.Unlock()
		if len(pending) == 0 {
			return nil
		}
		bindings, err := v.history.bindActiveTools(ctx, pending)
		if err != nil {
			return err
		}
		args := map[string]json.RawMessage{}
		for owner, binding := range bindings.byOwner {
			entry, readErr := v.history.readLocation(ctx, binding.location)
			if readErr != nil {
				bindings.close()
				return readErr
			}
			_, arguments, readErr := nativeBody(entry, binding.location.Index)
			if readErr != nil || arguments == nil {
				bindings.close()
				return HistoryError("source_unavailable")
			}
			args[owner] = arguments
		}
		s.mu.Lock()
		if !s.validLocked() || v.closed || v.failure != "" || ctx.Err() != nil {
			s.mu.Unlock()
			bindings.close()
			return HistoryError("stale_view")
		}
		for owner, binding := range bindings.byOwner {
			if _, known := v.bindings.byOwner[owner]; known {
				continue
			}
			for other, bound := range v.bindings.byOwner {
				if other != owner && bound.item.ID == binding.item.ID {
					err = HistoryError("source_unavailable")
				}
			}
			cost := int64(len(args[owner]) + 2048)
			if err == nil && !s.budget.reserve(cost) {
				err = HistoryError("too_large")
			}
			if err != nil {
				break
			}
			v.bindings.charged += cost
			v.bindings.byOwner[owner], v.arguments[owner] = binding, args[owner]
		}
		s.mu.Unlock()
		bindings.close()
		if err != nil {
			return err
		}
	}
}

func (v *piSourceWindow) canonical(cell piLiveCell) (piLiveCell, error) {
	if !v.needsAlias[cell.item.ID] {
		return cell, nil
	}
	owner := cell.item.ID
	canonical, err := v.bindings.canonical(cell)
	if err != nil {
		return piLiveCell{}, err
	}
	canonical.arguments = v.arguments[owner]
	if cell.item.ToolPhase == "succeeded" || cell.item.ToolPhase == "failed" {
		canonical.bodyKnown = true // full actual native arguments and authoritative final result are now both known
		canonical.item.ContentState = "complete"
	}
	return canonical, nil
}
func (v *piSourceWindow) canonicalID(owner string) string {
	if binding, exists := v.bindings.byOwner[owner]; exists {
		return binding.item.ID
	}
	return owner
}
func (v *piSourceWindow) revision(cell piLiveCell, revision uint64) piLiveCell {
	cell.item.Revision = revision
	if cell.item.BodyState == "deferred" || cell.callID != "" || !cell.bodyKnown {
		cell.item.BodyState = "deferred"
		cell.item.BodyRef = "live:" + v.history.signToken("live", piLiveReference{cell.item.ID, revision})
	}
	return cell
}

func (v *piSourceWindow) seal(ctx context.Context, h *piWindowHistory) error {
	v.history = h // setup owner only; Next/History are not published until seal returns
	for {
		if err := v.resolveAliases(ctx); err != nil {
			return err
		}
		s := v.source
		s.mu.Lock()
		if !s.validLocked() || v.closed || v.failure != "" || ctx.Err() != nil {
			s.mu.Unlock()
			return HistoryError("stale_view")
		}
		missing := false
		for id := range v.needsAlias {
			if _, exists := v.desired[id]; exists {
				if _, known := v.bindings.byOwner[id]; !known {
					missing = true
				}
			}
		}
		if missing {
			s.mu.Unlock()
			continue
		}
		H := v.version
		head := []protocol.ConversationHistoryItem{}
		overrides := map[string]protocol.ConversationHistoryItem{}
		for owner, raw := range v.desired {
			cell, err := v.canonical(raw)
			if err != nil {
				s.mu.Unlock()
				return err
			}
			cell = v.revision(cell, H)
			if !s.budget.reserve(2 * cell.charge()) {
				s.mu.Unlock()
				return HistoryError("too_large")
			}
			v.frozen[cell.item.ID], v.published[cell.item.ID] = cell, cell
			if v.needsAlias[owner] {
				overrides[cell.item.ID] = cell.item
			} else {
				head = append(head, cell.item)
			}
		}
		sort.Slice(head, func(i, j int) bool { return head[i].OrderKey < head[j].OrderKey })
		// sealWindow copies only already-bounded items; no file IO. h is not exposed yet.
		if err := h.sealWindow(H, head, overrides); err != nil {
			s.mu.Unlock()
			return err
		}
		v.meta = WindowReady{Stream: v.stream, SessionID: "", SourceEpoch: h.epoch, SnapshotSeq: H, WindowToken: h.initial,
			HistorySupport: "complete", Running: v.state.Running, Mode: ModeRPC, LiveRange: true}
		v.sent, v.applied, v.sealed, v.stateDirty = H, H, true, false
		clear(v.dirty)
		s.owner.releaseCompleted(v.cut.covered) // only after this same-F native prefix and aliases were validated
		s.mu.Unlock()
		return nil
	}
}

func (v *piSourceWindow) Ready() WindowReady { return v.meta }
func (v *piSourceWindow) Valid() bool {
	v.source.mu.Lock()
	defer v.source.mu.Unlock()
	return v.source.validLocked() && v.sealed && !v.closed && v.failure == ""
}
func (v *piSourceWindow) Applied(epoch string, commit uint64) error {
	v.source.mu.Lock()
	defer v.source.mu.Unlock()
	if !v.source.validLocked() || v.closed || !v.sealed || v.failure != "" || epoch != v.meta.SourceEpoch || commit > v.sent || commit < v.applied {
		return HistoryError("stale_view")
	}
	v.applied = commit
	return nil
}
func (v *piSourceWindow) History(ctx context.Context, request protocol.ConversationHistoryRequest) (protocol.ConversationHistoryPage, error) {
	if !v.Valid() {
		return protocol.ConversationHistoryPage{}, HistoryError("stale_view")
	}
	if request.Op != "body" {
		return v.history.page(ctx, request)
	}
	if !strings.HasPrefix(request.BodyRef, "live:") {
		return v.history.body(ctx, request)
	}
	if err := v.history.beginRead(); err != nil {
		return protocol.ConversationHistoryPage{}, err
	}
	defer v.history.endRead()
	var reference piLiveReference
	if request.ViewID != v.view || v.history.verifyToken("live", strings.TrimPrefix(request.BodyRef, "live:"), &reference) != nil {
		return protocol.ConversationHistoryPage{}, HistoryError("stale_view")
	}
	s := v.source
	s.mu.Lock()
	cell, exists := v.published[reference.ID]
	if !exists || cell.item.Revision != reference.Revision {
		cell, exists = v.frozen[reference.ID]
	}
	if !s.validLocked() || v.closed || !exists || cell.item.Revision != reference.Revision || !s.budget.reserve(cell.charge()) {
		s.mu.Unlock()
		return protocol.ConversationHistoryPage{}, HistoryError("stale_view")
	}
	s.mu.Unlock()
	defer s.budget.release(cell.charge()) // an overwritten/closed view must not uncharge this in-flight body
	full := cell.body
	if cell.callID != "" {
		// Charge the worst-case JSON escaping before allocating the combined body.
		charge := int64(len(cell.arguments)) + 6*int64(len(cell.output)) + 128
		if !s.budget.reserve(charge) {
			return protocol.ConversationHistoryPage{}, HistoryError("too_large")
		}
		defer s.budget.release(charge)
		raw, err := json.Marshal(struct {
			Arguments json.RawMessage `json:"arguments,omitempty"`
			Output    string          `json:"output"`
		}{cell.arguments, cell.output})
		if err != nil {
			return protocol.ConversationHistoryPage{}, HistoryError("source_unavailable")
		}
		full = string(raw)
	}
	return v.history.bodyText(ctx, request, full)
}

func (v *piSourceWindow) Next(ctx context.Context) (WindowChange, error) {
	for {
		s := v.source
		s.mu.Lock()
		if !s.validLocked() || v.closed {
			reason := v.failure
			if reason == "" {
				reason = "source_changed"
			}
			s.mu.Unlock()
			return WindowChange{ResyncReason: reason}, nil
		}
		if len(v.controls) > 0 {
			raw := v.controls[0]
			v.controls[0] = nil
			v.controls = v.controls[1:]
			v.controlBytes -= len(raw)
			s.budget.release(int64(len(raw)))
			s.mu.Unlock()
			return WindowChange{Control: raw}, nil
		}
		if v.failure != "" {
			reason := v.failure
			s.mu.Unlock()
			return WindowChange{ResyncReason: reason}, nil
		}
		v.startResolverLocked()
		if len(v.dirty) > 0 || v.stateDirty {
			change, err := v.nextLocked()
			if err != nil || change.Update != nil {
				s.mu.Unlock()
				return change, err
			}
		}
		s.mu.Unlock()
		select {
		case <-ctx.Done():
			return WindowChange{}, ctx.Err()
		case <-s.w.done:
			return WindowChange{ResyncReason: "source_unavailable"}, nil
		case <-v.wake:
		}
	}
}

// At most one per-view resolver and four shared source resolvers, event-driven and cancelled with the view.
// Native parent-chain proof stays off Next's control path, including controls arriving during the scan.
func (v *piSourceWindow) startResolverLocked() {
	if v.resolving {
		return
	}
	missing := false
	for id := range v.needsAlias {
		if _, exists := v.desired[id]; exists {
			if _, known := v.bindings.byOwner[id]; !known {
				missing = true
				break
			}
		}
	}
	if !missing {
		return
	}
	v.resolving = true
	v.resolverWorkers.Add(1)
	go func() {
		defer v.resolverWorkers.Done()
		err := v.resolveAliases(v.resolverCtx)
		v.source.mu.Lock()
		v.resolving = false
		if err != nil && v.source.validLocked() && !v.closed {
			v.failure = "source_unavailable"
		}
		v.signal()
		v.source.mu.Unlock()
	}()
}

func (v *piSourceWindow) nextLocked() (WindowChange, error) {
	u := &protocol.ConversationUpdate{Ref: v.ref, ViewID: v.view, SourceEpoch: v.meta.SourceEpoch,
		BaseSeq: v.sent, CommitSeq: v.sent + 1, Upserts: []protocol.ConversationHistoryItem{}, Removes: []string{}}
	if v.stateDirty {
		state := v.state
		u.State = &state
	}
	ids := make([]string, 0, len(v.dirty))
	for id := range v.dirty {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	adopted := []string{}
	cells := []piLiveCell{}
	readyItem := false
	for _, id := range ids {
		if v.needsAlias[id] {
			if _, exists := v.desired[id]; exists {
				if _, known := v.bindings.byOwner[id]; !known {
					continue
				}
			}
		}
		readyItem = true
		oldUpserts, oldRemoves := len(u.Upserts), len(u.Removes)
		if raw, exists := v.desired[id]; exists {
			cell, err := v.canonical(raw)
			if err != nil {
				return WindowChange{}, err
			}
			cell = v.revision(cell, u.CommitSeq)
			u.Upserts = append(u.Upserts, cell.item)
			cells = append(cells, cell)
		} else {
			u.Removes = append(u.Removes, v.canonicalID(id))
		}
		encoded, err := protocol.MarshalFrame(u)
		if err != nil || len(encoded) > protocol.ConversationLiveBytes {
			u.Upserts, u.Removes = u.Upserts[:oldUpserts], u.Removes[:oldRemoves]
			if len(cells) > oldUpserts {
				cells = cells[:oldUpserts]
			}
			break
		}
		adopted = append(adopted, id)
	}
	if len(adopted) == 0 && u.State == nil {
		if readyItem {
			return WindowChange{}, HistoryError("too_large")
		}
		return WindowChange{}, nil // only unresolved aliases remain; no false commit/watermark advancement
	}
	cost := int64(0)
	for _, cell := range cells {
		cost += cell.charge()
		if old, exists := v.published[cell.item.ID]; exists {
			cost -= old.charge()
		}
	}
	for _, id := range u.Removes {
		if old, exists := v.published[id]; exists {
			cost -= old.charge()
		}
	}
	indexEntries, indexCost, indexErr := v.liveIndex.prepare(v, cells, u.Removes, u.CommitSeq)
	if indexErr != nil {
		return WindowChange{}, indexErr
	}
	cost += indexCost
	if cost > 0 && !v.source.budget.reserve(cost) {
		return WindowChange{}, HistoryError("too_large")
	}
	if cost < 0 {
		v.source.budget.release(-cost)
	}
	v.liveIndex.apply(indexEntries, indexCost)
	for _, cell := range cells {
		v.published[cell.item.ID] = cell
	}
	for _, id := range u.Removes {
		delete(v.published, id)
	}
	for _, id := range adopted {
		delete(v.dirty, id)
	}
	v.sent, v.stateDirty = u.CommitSeq, false
	return WindowChange{Update: u}, nil
}

func (v *piSourceWindow) Command(ctx context.Context, raw json.RawMessage) error {
	var fields map[string]json.RawMessage
	var id, kind string
	if json.Unmarshal(raw, &fields) != nil || json.Unmarshal(fields["id"], &id) != nil || json.Unmarshal(fields["type"], &kind) != nil || id == "" || len(id) > 128 || kind == "" || len(kind) > 128 {
		return HistoryError("source_unavailable")
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	s := v.source
	s.mu.Lock()
	if !s.validLocked() || v.closed || !v.sealed || v.failure != "" || len(v.commands) >= 32 || v.commands[id] || !s.budget.reserve(piWindowCommandCharge) {
		s.mu.Unlock()
		return HistoryError("stale_view")
	}
	s.commandSeq++
	wire := "gui:" + s.owner.epoch + ":" + strconv.FormatUint(s.commandSeq, 10)
	v.commands[id] = true
	s.commands[wire] = piWindowCommand{view: v, generation: s.generation, id: id, kind: kind}
	s.mu.Unlock()
	fields["id"], _ = json.Marshal(wire)
	encoded, err := json.Marshal(fields)
	if err != nil || len(encoded) >= MaxRecord {
		s.mu.Lock()
		if _, exists := s.commands[wire]; exists {
			delete(s.commands, wire)
			delete(v.commands, id)
			s.budget.release(piWindowCommandCharge)
		}
		s.mu.Unlock()
		return HistoryError("too_large")
	}
	// The API's ref-ordered bounded actor owns this call. Immediate failures traverse the same wire map.
	s.w.commandContext(ctx, encoded, v.stream)
	return nil
}
func (v *piSourceWindow) Close() {
	s := v.source
	s.mu.Lock()
	if v.closed {
		s.mu.Unlock()
		return
	}
	v.closed = true
	v.resolverCancel()
	delete(s.views, v)
	for wire, command := range s.commands {
		if command.view == v {
			delete(s.commands, wire)
			delete(v.commands, command.id)
			s.budget.release(piWindowCommandCharge)
		}
	}
	for _, table := range []map[string]piLiveCell{v.desired, v.published, v.frozen} {
		for id, cell := range table {
			s.budget.release(cell.charge())
			delete(table, id)
		}
	}
	s.budget.release(int64(v.controlBytes))
	v.controlBytes = 0
	v.controls = nil
	v.arguments = nil
	s.budget.release(v.liveIndex.charged)
	v.liveIndex = publishedRangeIndex{}
	v.bindings.close()
	if len(s.views) == 0 {
		s.failLocked("source_unavailable")
	}
	v.signal()
	s.mu.Unlock()
	if v.history != nil {
		v.history.close()
	}
	if v.onClose != nil {
		v.onClose()
	}
}
