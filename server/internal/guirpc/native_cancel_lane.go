package guirpc

// Host-side negative permission replies cannot create a goroutine for every unsolicited request.
// @contract
// @pre native request identity only; never a client approval
// @post one lazy serial writer, max32 pending+inflight, <=1024B IDs and generation-fenced writes
// @err pressure/write uncertainty is visible and retires GUI projection only; never approve/replay
// @inv no idle loop or per-input goroutine; shutdown cancels and joins the writer
import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"sync"

	"github.com/agentmirror/agentmirror/internal/guitrace"
)

type nativeCancelKey struct {
	generation uint64
	id         string
}
type nativeCancelLane struct {
	mu                 sync.Mutex
	w                  *worker
	ctx                context.Context
	cancel             context.CancelFunc
	closed, running    bool
	pressureNotified   bool
	pressureGeneration uint64
	queue              []nativeCancelKey
	pending            map[nativeCancelKey]bool
	workers            sync.WaitGroup
}

func (w *worker) cancelNativeInteraction(id string) {
	select {
	case <-w.done:
		return
	default:
	}
	if id == "" || len(id) > 1024 {
		w.cancelFailure("native_cancel_identity_limit", len(id), 0, w.sourceGeneration.Load())
		return
	}
	w.nativeCancelMu.Lock()
	lane := w.nativeCancels
	if lane == nil {
		ctx, cancel := context.WithCancel(context.Background())
		lane = &nativeCancelLane{w: w, ctx: ctx, cancel: cancel, pending: map[nativeCancelKey]bool{}}
		w.nativeCancels = lane
	}
	lane.mu.Lock()
	w.nativeCancelMu.Unlock()
	if lane.closed {
		lane.mu.Unlock()
		return
	}
	key := nativeCancelKey{w.sourceGeneration.Load(), id}
	if lane.pending[key] {
		lane.mu.Unlock()
		return
	}
	if len(lane.pending) >= 32 {
		count := len(lane.pending)
		notify := !lane.pressureNotified || lane.pressureGeneration != key.generation
		lane.pressureNotified, lane.pressureGeneration = true, key.generation
		lane.mu.Unlock()
		if notify {
			w.cancelFailure("native_cancel_pressure", len(id), count, key.generation)
		}
		return
	}
	lane.pending[key] = true
	lane.queue = append(lane.queue, key)
	if !lane.running {
		lane.running = true
		lane.workers.Add(1)
		go lane.run()
	}
	lane.mu.Unlock()
}
func (w *worker) cancelFailure(cause string, bytes, count int, generation uint64) {
	guitrace.Log(slog.LevelWarn, cause, slog.Int("native_id_bytes", bytes), slog.Int("id_limit", 1024), slog.Int("pending_count", count), slog.Int("pending_limit", 32))
	if source := w.windowSource.Load(); source != nil {
		source.mu.Lock()
		if source.generation == generation && source.validLocked() {
			source.failLocked("source_unavailable")
		}
		source.mu.Unlock()
	}
}
func (l *nativeCancelLane) stop() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.closed = true
	l.cancel()
	for _, job := range l.queue {
		delete(l.pending, job)
	}
	l.queue = nil
}
func (l *nativeCancelLane) run() {
	defer l.workers.Done()
	for {
		l.mu.Lock()
		if l.closed || len(l.queue) == 0 {
			l.running = false
			l.mu.Unlock()
			return
		}
		job := l.queue[0]
		l.queue[0] = nativeCancelKey{}
		l.queue = l.queue[1:]
		l.mu.Unlock()
		raw, _ := json.Marshal(map[string]any{"type": "extension_ui_response", "id": job.id, "cancelled": true})
		ctx, cancel := context.WithTimeout(l.ctx, writeTimeout)
		err := l.w.inputGate.write(ctx, nil, true, func(ctx context.Context) error {
			l.w.inputMu.Lock()
			defer l.w.inputMu.Unlock()
			if l.w.sourceGeneration.Load() != job.generation {
				return HistoryError("source_changed")
			}
			return l.w.writeInputLocked(ctx, raw, false, "")
		})
		cancel()
		l.mu.Lock()
		delete(l.pending, job)
		l.mu.Unlock()
		if err != nil && !errors.Is(err, context.Canceled) && !errors.Is(err, HistoryError("source_changed")) {
			l.w.cancelFailure("native_cancel_unconfirmed", len(job.id), 0, job.generation)
		}
	}
}
