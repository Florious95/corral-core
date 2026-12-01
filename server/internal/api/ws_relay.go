package api

import (
	"context"

	"github.com/agentmirror/agentmirror/internal/protocol"
)

// relay watches loss even while the initial snapshot is pending, then forwards
// deltas. Overflow aborts the connection without flushing old frames.
// On unexpected stream close (pane died or pipe displaced) it
// sendError so the client is not left frozen on the last frame, then tears
// down the subscription so a later input on the same ref gets not_subscribed
// instead of a silent no-op. Voluntary unsubscribe cancels ctx first and
// stays silent (docs/protocol.md §4.2). The context is the subscription's
// own; teardown cancels it when the connection closes.
func (c *wsConn) relay(ctx context.Context, sub *subscription, ch <-chan []byte) {
	loss := sub.loss
	ready := sub.ready
	defer func() {
		if sub.relayDone != nil {
			defer close(sub.relayDone)
		}
		// Single teardown path (fix-host-pane-geometry-accounting 契约 2): the
		// pane restore runs on relay stream end too, exactly like the explicit
		// unsubscribe / connection close / server close routes. restoreOnce keeps
		// this idempotent if subscribeCancel/teardown already released it.
		teardownSubscription(sub)
		// Remove only if this subscription is still the live one for the ref
		// (a re-subscribe may have replaced it concurrently).
		c.subsMu.Lock()
		if c.subs[sub.ref] == sub {
			delete(c.subs, sub.ref)
		}
		c.subsMu.Unlock()
	}()
	if c.beforeRelay != nil {
		c.beforeRelay(sub)
	}
	for {
		// A live reflow gate can have a continuously readable pipe. Check loss
		// before entering that drain path so a loss signal cannot be starved by
		// redraw chunks while the initial snapshot is blocked.
		if loss != nil {
			select {
			case cause, ok := <-loss:
				if ok && ctx.Err() == nil {
					c.abortConnection("mirror_loss: " + cause.Error())
					return
				}
				loss = nil
			default:
			}
		}
		// During the initial reflow epoch, consume pipe chunks even though the
		// first-frame ready latch is still closed. gate.route discards them and
		// wakes the quiet timer; once the gate ends we return to the ready latch
		// so post-quiet bytes cannot overtake the initial snapshot.
		if ready != nil && (sub.gate == nil || !sub.gate.isActive()) {
			select {
			case <-ready:
				if ctx.Err() != nil {
					return
				}
				ready = nil
			case cause, ok := <-loss:
				if ok && ctx.Err() == nil {
					c.abortConnection("mirror_loss: " + cause.Error())
					return
				}
				loss = nil
			case <-sub.initialFailed:
				// Detach synchronizes with fanout publication and prevents new
				// loss. Cancellation belongs to deferred teardown, after this
				// sole consumer has accounted for the committed cause.
				if sub.detach != nil {
					sub.detach()
				}
				select {
				case cause, ok := <-loss:
					if ok && ctx.Err() == nil {
						c.abortConnection("mirror_loss: " + cause.Error())
					}
				default:
				}
				return
			case <-ctx.Done():
				return
			}
			continue
		}
		// Prefer a loss that raced with a data notification. This check plus
		// the post-receive check below prevents already-buffered stale chunks
		// from being actively drained after the loss boundary.
		if loss != nil {
			select {
			case cause, ok := <-loss:
				if ok && ctx.Err() == nil {
					c.abortConnection("mirror_loss: " + cause.Error())
					return
				}
				loss = nil
			default:
			}
		}
		select {
		case cause, ok := <-loss:
			if ok && ctx.Err() == nil {
				c.abortConnection("mirror_loss: " + cause.Error())
				return
			}
			loss = nil
		case chunk, ok := <-ch:
			if !ok {
				// A loss closes the data channel too; consume its independent
				// signal before preserving the displaced-pipe ErrorFrame path.
				if loss != nil {
					select {
					case cause, lossOK := <-loss:
						if lossOK && ctx.Err() == nil {
							c.abortConnection("mirror_loss: " + cause.Error())
							return
						}
						loss = nil
					default:
					}
				}
				// Unexpected close (pane gone, or the pipe was stolen): the
				// client must see a control frame, not a frozen last frame.
				// Voluntary unsubscribe/teardown cancels ctx first, so that
				// path stays silent as protocol §4.2 requires.
				if ctx.Err() == nil && !c.catalogAborted.Load() {
					c.sendError(protocol.ErrCodeSessionNotFound, "mirror closed: pipe displaced or pane gone")
				}
				return
			}
			if loss != nil {
				select {
				case cause, lossOK := <-loss:
					if lossOK && ctx.Err() == nil {
						c.abortConnection("mirror_loss: " + cause.Error())
						return
					}
					loss = nil
				default:
				}
			}
			if c.catalogAborted.Load() {
				return
			}
			sent := true
			if sub.gate == nil {
				sub.gate = newReflowGate()
			}
			sub.gate.route(chunk, func(epoch uint64) {
				// A chunk selected while the initial gate was active can race
				// gate.end. Keep it behind the first snapshot rather than letting
				// it overtake the still-closed ready latch. Once the handler has
				// closed this backlog, normal routing is safe again.
				if ready != nil {
					sub.pendingMu.Lock()
					if !sub.pendingClosed {
						sub.pending = append(sub.pending, pendingDelta{
							epoch: epoch,
							data:  append([]byte(nil), chunk...),
						})
						sub.pendingMu.Unlock()
						return
					}
					sub.pendingMu.Unlock()
				}
				frame, err := protocol.EncodeBinary(protocol.BinaryPayload{
					Kind: protocol.KindDelta,
					Ref:  sub.ref,
					Data: chunk,
				})
				if err != nil {
					c.s.log.Debug("ws: encode delta", "conn", c.id, "err", err)
					return
				}
				sent = c.sendMirrorWaitRef(ctx, loss, sub.ref, epoch, frame)
			}, func() {
				c.connMetrics.recordReflowDiscarded(len(chunk))
			})
			if !sent {
				return
			}
		case <-sub.initialFailed:
			// The handler may close initialFailed while a chunk selected under
			// the reflow gate is still being drained. Keep the same loss-first
			// handoff as the ready-latch path instead of waiting forever.
			if sub.detach != nil {
				sub.detach()
			}
			select {
			case cause, ok := <-loss:
				if ok && ctx.Err() == nil {
					c.abortConnection("mirror_loss: " + cause.Error())
				}
			default:
			}
			return
		case <-ctx.Done():
			return
		}
	}
}
