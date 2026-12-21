package guirpc

// One demand-created typed source observes real native ingress; views never consume legacy replay.
// @consumes internal/protocol
// @contract
// @pre native process/input generation is verified; all ingress and same-F freezes use this owner
// @post F retains active owners, future changes are typed/coalesced, completed payload has explicit handoff
// @err source generation/ambiguity/cache loss retires observers, not native I/O or healthy WS
// @inv no file IO under source.mu, no raw transcript queue, shared 64MiB budget includes each view

import (
	"bytes"
	"encoding/json"
	"sync"

	"github.com/agentmirror/agentmirror/internal/protocol"
)

type piWindowSource struct {
	mu          sync.Mutex
	w           *worker
	generation  uint64
	nativeEpoch string // first verified capture; a new projection owner must mint a distinct source epoch
	budget      *windowCacheBudget
	owner       *piLiveOwner
	views       map[*piSourceWindow]struct{}
	commands    map[string]piWindowCommand // unique native wire ID -> one original view owner
	commandSeq  uint64
	closed      bool
}

type piWindowCommand struct {
	view       *piSourceWindow
	generation uint64
	id, kind   string
}

const piWindowCommandCharge = 512

type piWindowCut struct {
	ordinal uint64
	covered []string
	state   protocol.ConversationLiveState
}

func newPiWindowSource(w *worker, budget *windowCacheBudget) *piWindowSource {
	return &piWindowSource{w: w, generation: w.sourceGeneration.Load(), budget: budget,
		owner: newPiLiveOwner(newStreamID(), budget), views: map[*piSourceWindow]struct{}{}, commands: map[string]piWindowCommand{}}
}

func (s *piWindowSource) failLocked(reason string) {
	if s.closed {
		return
	}
	s.closed = true
	s.owner.close()
	for wire, command := range s.commands {
		delete(command.view.commands, command.id)
		delete(s.commands, wire)
		s.budget.release(piWindowCommandCharge)
	}
	for v := range s.views {
		v.failure = reason
		v.resolverCancel()
		v.signal()
	}
}
func (s *piWindowSource) invalidate() {
	s.mu.Lock()
	s.failLocked("source_changed")
	s.mu.Unlock()
}
func (s *piWindowSource) validLocked() bool {
	return !s.closed && s.generation == s.w.sourceGeneration.Load()
}

func (s *piWindowSource) observe(ordinal uint64, h header, raw []byte) {
	s.applyObserved(ordinal, h, raw)
}

func (s *piWindowSource) applyObserved(ordinal uint64, h header, raw []byte) {
	// Large internal query replies are not transcript/control events. F is frozen separately by the gate.
	if h.Type == "response" && h.Command != "get_state" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.validLocked() {
		s.failLocked("source_changed")
		return
	}
	delta, err := s.owner.apply(ordinal, raw)
	if err != nil {
		s.failLocked("source_unavailable")
		return
	}
	allCaptured := true
	for v := range s.views {
		if !v.captured {
			allCaptured = false
			continue
		}
		if v.closed || v.failure != "" {
			continue
		}
		for _, cell := range delta.upserts {
			if !v.putDesired(cell) {
				break
			}
		}
		for _, id := range delta.removes {
			v.dropDesired(id)
			v.dirty[id] = true
		}
		if delta.state != nil {
			v.state = *delta.state
			v.stateDirty = true
		}
		if len(delta.upserts) > 0 || len(delta.removes) > 0 || delta.state != nil {
			v.version++
			v.signal()
		}
	}
	if allCaptured && len(s.views) > 0 {
		// Every current view now owns a charged immutable copy; unrelated ingress is not the handoff.
		ids := make([]string, 0, len(delta.upserts))
		for _, cell := range delta.upserts {
			ids = append(ids, cell.item.ID)
		}
		s.owner.releaseCompleted(ids)
	}
}

// projected is called only with the existing worker's sanitized control, never raw native UI requests.
// Its lock order is worker.mu -> source.mu; source code never acquires worker.mu while holding source.mu.
func (s *piWindowSource) projected(raw []byte, kind string) {
	if kind != "response" && kind != "extension_ui_request" && kind != "interaction_resolved" {
		return
	}
	var response struct {
		ID      string `json:"id"`
		Command string `json:"command"`
	}
	oversize := len(raw) > protocol.ConversationLiveBytes-1024
	if kind == "response" {
		if oversize {
			response.ID = nativeReplyID(raw)
		} else if json.Unmarshal(raw, &response) != nil {
			return
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.validLocked() {
		s.failLocked("source_changed")
		return
	}
	if kind == "response" {
		command, exists := s.commands[response.ID]
		if !exists {
			return
		}
		delete(s.commands, response.ID)
		delete(command.view.commands, command.id)
		s.budget.release(piWindowCommandCharge)
		if command.generation != s.generation || command.view.closed || command.view.failure != "" {
			return
		}
		if oversize || response.Command != command.kind {
			raw, _ = json.Marshal(map[string]any{"type": "response", "id": command.id, "command": command.kind, "success": false, "error": "主机结果未确认"})
		} else {
			var fields map[string]json.RawMessage
			if json.Unmarshal(raw, &fields) != nil {
				return
			}
			fields["id"], _ = json.Marshal(command.id)
			raw, _ = json.Marshal(fields)
		}
		s.queueControlLocked(command.view, raw, false)
		return
	}
	for v := range s.views {
		s.queueControlLocked(v, raw, true)
	}
}
func (s *piWindowSource) queueControlLocked(v *piSourceWindow, raw []byte, deduplicate bool) {
	if v.closed || v.failure != "" {
		return
	}
	if deduplicate {
		for _, queued := range v.controls {
			if bytes.Equal(queued, raw) {
				return
			}
		}
	}
	if len(raw) > protocol.ConversationLiveBytes-1024 || len(v.controls) >= 32 || v.controlBytes+len(raw) > 64<<10 || !s.budget.reserve(int64(len(raw))) {
		v.failure = "source_unavailable"
		v.signal()
		return
	}
	v.controls = append(v.controls, append(json.RawMessage(nil), raw...))
	v.controlBytes += len(raw)
	v.signal()
}

func (s *piWindowSource) freeze(v *piSourceWindow, ordinal uint64) (any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.validLocked() || v.closed || v.captured {
		return nil, HistoryError("stale_view")
	}
	v.state = protocol.ConversationLiveState{Running: s.owner.running || s.owner.compacting, Queued: s.owner.queued, Mode: ModeRPC}
	cells := s.owner.prefixActiveSnapshot()
	for _, cell := range cells {
		if !v.putDesired(cell) {
			return nil, HistoryError("too_large")
		}
		if cell.callID != "" && cell.assistantEnded {
			v.needsAlias[cell.item.ID] = true
		}
	}
	v.captured = true
	v.cut = piWindowCut{ordinal: ordinal, covered: s.owner.prefixCovered(), state: v.state}
	return v.cut, nil
}

func (v *piSourceWindow) signal() {
	select {
	case v.wake <- struct{}{}:
	default:
	}
}
func (v *piSourceWindow) putDesired(cell piLiveCell) bool {
	old := v.desired[cell.item.ID]
	cost := cell.charge()
	if old.item.ID != "" {
		cost -= old.charge()
	}
	if cost > 0 && !v.source.budget.reserve(cost) {
		v.failure = "source_unavailable"
		v.signal()
		return false
	}
	if cost < 0 {
		v.source.budget.release(-cost)
	}
	v.desired[cell.item.ID] = cell
	v.dirty[cell.item.ID] = true
	if cell.orphanResult || cell.needsPrefix {
		v.needsAlias[cell.item.ID] = true
	}
	return true
}
func (v *piSourceWindow) dropDesired(id string) {
	if old, exists := v.desired[id]; exists {
		v.source.budget.release(old.charge())
		delete(v.desired, id)
	}
}
