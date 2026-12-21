package guirpc

// Pi's audited marker/query callback ordering is a provider-specific source boundary.
// @contract
// @pre caller binds real process/session/source identity and supplies a bounded no-IO owner freezer
// @post marker reply precedes the isolated query write; F/state freeze precedes reply wake and barrier release
// @err cancellation/preemption/mutation/deadline is a local capture error, never native/WS cancellation
// @inv one shared five-second marker+query deadline; no inputMu/session.mu/worker.mu held awaiting replies

import (
	"context"
	"encoding/json"
)

func (w *worker) capturePiCut(ctx context.Context, owner, since string, freeze func(uint64) (any, error)) (result nativeIngressCut, resultErr error) {
	if owner == "" || freeze == nil {
		return nativeIngressCut{}, errNativeFence
	}
	generation := w.sourceGeneration.Load()
	fence, err := w.inputGate.begin(ctx, owner)
	if err != nil {
		return nativeIngressCut{}, err
	}
	defer func() {
		w.inputGate.mu.Lock()
		if resultErr != nil && fence.failure != nil {
			resultErr = fence.failure
		}
		w.inputGate.mu.Unlock()
	}()
	defer fence.cancel()
	defer w.inputGate.invalidate(fence)
	// A mutation publishes switching before invalidating a registered fence. Rechecking after begin
	// closes the inverse race where a new capture registers between those two operations.
	w.inputMu.Lock()
	available := !w.switching && w.stdin != nil
	w.inputMu.Unlock()
	if !available {
		return nativeIngressCut{}, errNativeFence
	}
	w.inputGate.mu.Lock()
	fence.freeze = func(ordinal uint64) (any, error) {
		if w.sourceGeneration.Load() != generation {
			return nil, errNativeFence
		}
		return freeze(ordinal)
	}
	w.inputGate.mu.Unlock()
	marker, err := w.requestContextInFence(fence.ctx, map[string]any{"type": "get_state"}, switchReplyTimeout, fence)
	if err != nil {
		return nativeIngressCut{}, err
	}
	if w.sourceGeneration.Load() != generation {
		return nativeIngressCut{}, errNativeFence
	}
	command := map[string]any{"type": "get_entries"}
	if since != "" {
		command["since"] = since
	}
	data, err := w.requestContextInFence(fence.ctx, command, switchReplyTimeout, fence)
	if err != nil {
		return nativeIngressCut{}, err
	}
	if fence.state.Load() != 1 || w.sourceGeneration.Load() != generation || ctx.Err() != nil {
		return nativeIngressCut{}, errNativeFence
	}
	cut := fence.cut
	cut.marker, cut.data = json.RawMessage(marker), json.RawMessage(data)
	return cut, nil
}
