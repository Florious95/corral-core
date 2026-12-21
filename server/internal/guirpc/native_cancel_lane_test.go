package guirpc

import (
	"context"
	"encoding/json"
	"fmt"
	"sync/atomic"
	"testing"
	"time"
)

func TestNativeCancelLaneBoundedGenerationFencedAndJoined(t *testing.T) {
	entered, release := make(chan struct{}, 1), make(chan struct{})
	var writes atomic.Int32
	w := newWorker(contextInputFunc(func(ctx context.Context, raw []byte) error {
		var message struct {
			Type      string
			Cancelled bool
		}
		if json.Unmarshal(raw, &message) != nil || message.Type != "extension_ui_response" || !message.Cancelled {
			t.Error("not a negative reply")
		}
		writes.Add(1)
		entered <- struct{}{}
		select {
		case <-release:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}))
	defer w.shutdown()
	w.cancelNativeInteraction("first")
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("writer not entered")
	}
	for n := 0; n < 1000; n++ {
		w.cancelNativeInteraction(fmt.Sprint("native-", n))
	}
	w.nativeCancelMu.Lock()
	lane := w.nativeCancels
	w.nativeCancelMu.Unlock()
	lane.mu.Lock()
	pending := len(lane.pending)
	lane.mu.Unlock()
	if pending != 32 {
		t.Fatal("pending+inflight cap", pending)
	}
	w.sourceGeneration.Add(1) // deterministic source replacement before any queued write may pass its guard
	fresh := newPiWindowSource(w, &windowCacheBudget{})
	w.windowSource.Store(fresh)
	close(release)
	lane.workers.Wait()
	if writes.Load() != 1 {
		t.Fatal("stale cancellation reached replacement", writes.Load())
	}
	fresh.mu.Lock()
	valid := fresh.validLocked()
	fresh.mu.Unlock()
	if !valid {
		t.Fatal("old cancellation poisoned the new GUI generation")
	}
	lane.mu.Lock()
	pending = len(lane.pending)
	running := lane.running
	lane.mu.Unlock()
	if pending != 0 || running {
		t.Fatal("cancellation lane residue", pending, running)
	}
	w.shutdown()
}
func TestNativeCancelLaneShutdownCancelsActualInFlightContext(t *testing.T) {
	entered := make(chan struct{})
	w := newWorker(contextInputFunc(func(ctx context.Context, _ []byte) error { close(entered); <-ctx.Done(); return ctx.Err() }))
	w.cancelNativeInteraction("first")
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("writer not entered")
	}
	w.cancelNativeInteraction("queued")
	done := make(chan struct{})
	go func() { w.shutdown(); close(done) }()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("shutdown did not cancel/join writer")
	}
	w.nativeCancels.mu.Lock()
	pending := len(w.nativeCancels.pending)
	w.nativeCancels.mu.Unlock()
	if pending != 0 {
		t.Fatal("shutdown queue residue", pending)
	}
}
