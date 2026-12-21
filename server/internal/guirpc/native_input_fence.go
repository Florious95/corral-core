package guirpc

// A capture fence orders native writes without holding worker/session locks while replies arrive.
// @contract
// @pre every native write (including permission replies) enters this same gate; caller checks source epoch
// @post marker and query writes are isolated until ingress freezes their matching reply boundary
// @err total capture deadline, cancellation, write error and urgent preemption invalidate the token
// @inv no polling, unbounded input goroutine or lock held while waiting for a native response

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
)

var errNativeFence = errors.New("native history capture invalidated")

type nativeCaptureFence struct {
	owner   string
	ctx     context.Context
	cancel  context.CancelFunc
	done    chan struct{}
	once    sync.Once
	state   atomic.Uint32 // 0 active; 1 ingress captured; 2 invalid
	stop    func() bool
	queryID string                    // gate.mu, registered before the query is written
	freeze  func(uint64) (any, error) // bounded owner-state copy; no IO or worker/session locks
	cut     nativeIngressCut          // immutable after successful ingress capture
	failure error                     // gate.mu; local framing rejection, never a fake response
}

// nativeInputGate's single write permit also covers fence registration, closing the admission/write race.
// It is not inputMu: ingress never takes this permit or waits for a native writer.
type nativeInputGate struct {
	mu        sync.Mutex
	active    *nativeCaptureFence
	permit    chan struct{}
	ingressMu sync.Mutex // ordered native reader only; never acquired by a waiting input writer
	ordinal   uint64
	queries   map[string]struct{} // <=32 written captures, including late timed-out replies
}

func newNativeInputGate() *nativeInputGate {
	g := &nativeInputGate{permit: make(chan struct{}, 1)}
	g.permit <- struct{}{}
	return g
}

func (g *nativeInputGate) begin(ctx context.Context, owner string) (*nativeCaptureFence, error) {
	bounded, cancel := context.WithTimeout(ctx, switchReplyTimeout)
	select {
	case <-bounded.Done():
		cancel()
		return nil, bounded.Err()
	case <-g.permit:
	}
	defer func() { g.permit <- struct{}{} }()
	if err := bounded.Err(); err != nil {
		cancel()
		return nil, err
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.active != nil {
		cancel()
		return nil, errNativeFence
	}
	f := &nativeCaptureFence{owner: owner, ctx: bounded, cancel: cancel, done: make(chan struct{})}
	g.active = f
	f.stop = context.AfterFunc(bounded, func() { g.invalidate(f) })
	return f, nil
}

// write serializes the actual input operation, not its response. Waiting on another capture is lock-free.
func (g *nativeInputGate) write(ctx context.Context, fence *nativeCaptureFence, urgent bool, fn func(context.Context) error) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-g.permit:
		}
		g.mu.Lock()
		active := g.active
		if fence != nil && (active != fence || fence.state.Load() != 0 || fence.ctx.Err() != nil) {
			g.mu.Unlock()
			g.permit <- struct{}{}
			return errNativeFence
		}
		if active != nil && active != fence && !urgent {
			wait := active.done
			g.mu.Unlock()
			g.permit <- struct{}{}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-wait:
				continue
			}
		}
		if active != nil && active != fence {
			g.finishLocked(active, false)
		}
		g.mu.Unlock()
		writeCtx := ctx
		if fence != nil {
			writeCtx = fence.ctx
		}
		err := fn(writeCtx)
		g.permit <- struct{}{}
		if err != nil && fence != nil {
			g.invalidate(fence)
		}
		return err
	}
}

// nativeIngressCut is F plus the same-owner active/control state, not a live commit sequence.
type nativeIngressCut struct {
	ordinal      uint64
	state        any
	marker, data []byte
}

func (g *nativeInputGate) bindQuery(f *nativeCaptureFence, id string) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.active != f || f.state.Load() != 0 || f.freeze == nil || f.queryID != "" {
		return errNativeFence
	}
	if err := g.rememberHistoryQueryLocked(id); err != nil {
		return err
	}
	f.queryID = id
	return nil
}

func (g *nativeInputGate) registerHistoryQuery(id string) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.rememberHistoryQueryLocked(id)
}
func (g *nativeInputGate) rememberHistoryQueryLocked(id string) error {
	if len(g.queries) >= 32 {
		return errNativeFence
	}
	if g.queries == nil {
		g.queries = make(map[string]struct{})
	}
	g.queries[id] = struct{}{}
	return nil
}

// record runs before legacy filtering/waiter delivery, including internal replies and toolResult ends.
// The freeze callback is a bounded in-memory copy of already reduced owner state, not a JSON/file scan.
func (g *nativeInputGate) record(h header, observe func(uint64)) {
	g.ingressMu.Lock()
	defer g.ingressMu.Unlock()
	g.ordinal++
	ordinal := g.ordinal
	if observe != nil {
		observe(ordinal)
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if h.Type == "response" {
		delete(g.queries, h.ID)
	}
	f := g.active
	if f == nil || f.queryID == "" || h.Type != "response" || h.ID != f.queryID {
		return
	}
	if h.Command != "get_entries" || h.Success == nil || !*h.Success || f.ctx.Err() != nil {
		g.finishLocked(f, false)
		return
	}
	state, err := f.freeze(ordinal)
	if err != nil || f.ctx.Err() != nil {
		g.finishLocked(f, false)
		return
	}
	f.cut.ordinal, f.cut.state = ordinal, state
	if f.state.CompareAndSwap(0, 1) {
		g.finishLocked(f, true)
	}
}

// rejectLargeQuery rejects only registered internal get_entries/get_messages IDs. Timed-out IDs
// remain bounded tombstones until their real reply is consumed, so a late giant reply is safe too.
func (g *nativeInputGate) rejectLargeQuery(id string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if _, known := g.queries[id]; !known {
		return false
	}
	if f := g.active; f != nil && f.queryID == id {
		f.failure = errNativeHistoryLimit
		g.finishLocked(f, false)
	}
	return true
}

func (g *nativeInputGate) droppedQuery(id string) {
	g.ingressMu.Lock()
	defer g.ingressMu.Unlock()
	g.ordinal++
	g.mu.Lock()
	delete(g.queries, id)
	g.mu.Unlock()
}

// captured is used by gate unit fixtures; production capture goes through record before its waiter.
func (g *nativeInputGate) captured(f *nativeCaptureFence) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.active != f || f.ctx.Err() != nil || !f.state.CompareAndSwap(0, 1) {
		return false
	}
	g.finishLocked(f, true)
	return true
}

func (g *nativeInputGate) invalidateCurrent() {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.active != nil {
		g.finishLocked(g.active, false)
	}
}

func (g *nativeInputGate) invalidate(f *nativeCaptureFence) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.active == f {
		g.finishLocked(f, false)
	}
}

func (g *nativeInputGate) finishLocked(f *nativeCaptureFence, captured bool) {
	if !captured {
		f.state.Store(2)
	}
	if g.active == f {
		g.active = nil
	}
	if f.stop != nil {
		f.stop()
	}
	f.once.Do(func() { close(f.done) })
	if !captured {
		f.cancel()
	} // Successful capture is already ordered; caller releases its context after consuming the reply.
}
