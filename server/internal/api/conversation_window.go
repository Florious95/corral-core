package api

// Window relay transfers bounded committed items, never the native legacy transcript replay.
// @consumes internal/guirpc
// @consumes internal/protocol
// @contract
// @pre both capabilities negotiated and WindowTransport supplies a verified session/view/source cut
// @post Ready precedes contiguous live commits; HTTP owns history; Applied alone grants live credit
// @err credit/source/gap failure retires only this GUI view with a small scoped resync
// @inv every encoded WS envelope <=16KiB; all ref credits share the physical connection budget

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"

	"github.com/agentmirror/agentmirror/internal/discovery"
	"github.com/agentmirror/agentmirror/internal/guirpc"
	"github.com/agentmirror/agentmirror/internal/protocol"
)

func newConversationViewID() (string, error) {
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(id[:]), nil
}

func (c *wsConn) relayConversationWindow(sub *conversationSub, pane discovery.Pane) {
	defer c.closeConversationSub(sub)
	factory, ok := c.s.conversations.(guirpc.WindowTransport)
	if !ok {
		c.endConversation(sub, false)
		return
	}
	openCtx, stop := context.WithTimeout(sub.ctx, conversationDialTimeout)
	window, err := factory.OpenWindow(openCtx, pane, sub.viewID)
	stop()
	if errors.Is(err, guirpc.ErrTerminalMode) {
		c.relayConversationTerminal(sub)
		return
	}
	if err != nil {
		c.endConversation(sub, false)
		return
	}
	meta := window.Ready()
	h := meta.SnapshotSeq
	ready := &protocol.ConversationReady{Ref: sub.ref, Stream: meta.Stream, HistoryMode: "windowed", SessionID: meta.SessionID,
		ViewID: sub.viewID, SourceEpoch: meta.SourceEpoch, SnapshotSeq: &h, WindowToken: meta.WindowToken,
		HistorySupport: meta.HistorySupport, SourceOmitted: meta.SourceOmitted, Running: meta.Running,
		Mode: meta.Mode, ServerTimeMS: time.Now().UnixMilli()}
	_, rangeImplemented := window.(guirpc.LiveRangeWindow)
	ready.LiveRange = c.conversationRangeCap.Load() && meta.LiveRange && rangeImplemented
	if ready.Validate() != nil || !window.Valid() {
		window.Close()
		c.endConversation(sub, false)
		return
	}
	lease := &conversationWindowLease{owner: c, sub: sub, window: window, meta: meta, principal: c.windowPrincipal}
	sub.writeMu.Lock()
	sub.stream, sub.mode = meta.Stream, meta.Mode
	sub.switchable = meta.Mode == guirpc.ModeRPC || meta.Mode == guirpc.ModeTUI
	sub.writeMu.Unlock()
	c.convMu.Lock()
	if c.convSubs[sub.ref] != sub || sub.ctx.Err() != nil {
		c.convMu.Unlock()
		lease.close()
		return
	}
	sub.window, sub.lease = window, lease
	c.s.registerConversationWindow(lease)
	c.convMu.Unlock()
	if !c.sendWindowFrame(sub, ready, 0, true, false) {
		return
	}
	last := meta.SnapshotSeq
	for sub.ctx.Err() == nil {
		change, err := window.Next(sub.ctx)
		if err != nil {
			c.resyncConversationWindow(sub, meta, "source_unavailable")
			return
		}
		if change.ResyncReason != "" {
			c.resyncConversationWindow(sub, meta, change.ResyncReason)
			return
		}
		if change.Update != nil {
			u := *change.Update
			u.Ref, u.ViewID, u.SourceEpoch = sub.ref, sub.viewID, meta.SourceEpoch
			if u.BaseSeq != last || u.Validate() != nil {
				c.resyncConversationWindow(sub, meta, "gap")
				return
			}
			if !c.sendWindowFrame(sub, &u, u.CommitSeq, false, false) {
				c.resyncConversationWindow(sub, meta, "credit_exhausted")
				return
			}
			last = u.CommitSeq
		} else if len(change.Control) != 0 {
			var header struct {
				Type string `json:"type"`
			}
			if json.Unmarshal(change.Control, &header) != nil {
				c.resyncConversationWindow(sub, meta, "source_unavailable")
				return
			}
			switch header.Type {
			case "response", "extension_ui_request", "interaction_resolved", "conversation_mode":
			default:
				c.resyncConversationWindow(sub, meta, "source_unavailable")
				return
			}
			frame := &protocol.ConversationEvent{Ref: sub.ref, ViewID: sub.viewID, SourceEpoch: meta.SourceEpoch, Event: change.Control}
			if !c.sendWindowFrame(sub, frame, 0, true, false) {
				c.resyncConversationWindow(sub, meta, "credit_exhausted")
				return
			}
		} else {
			c.resyncConversationWindow(sub, meta, "source_unavailable")
			return
		}
	}
}

// terminal controls retain their view fence on wire but survive local observer retirement.
func (c *wsConn) sendWindowFrame(sub *conversationSub, frame protocol.Typed, seq uint64, control, terminal bool) bool {
	body, err := protocol.MarshalFrame(frame)
	if err != nil || len(body) > protocol.ConversationLiveBytes {
		return false
	}
	var ticket *conversationCreditTicket
	if terminal {
		ticket = c.convCredit.reserveTerminal(len(body))
	} else {
		ticket = c.convCredit.reserve(sub, seq, len(body), control)
	}
	if ticket == nil {
		return false
	}
	c.sendMu.RLock()
	defer c.sendMu.RUnlock()
	if c.ctx.Err() != nil || sub.ctx.Err() != nil || c.catalogAborted.Load() {
		ticket.written(true)
		return false
	}
	c.guiPendingBytes.Add(int64(len(body)))
	message := wsMsg{typ: wsText, data: body, guiBytes: len(body), guiQueuedAt: time.Since(perfOrigin).Nanoseconds(), guiCredit: ticket}
	if !terminal {
		message.guiSub = sub
	}
	select {
	case c.sendCh <- message:
		return true
	case <-sub.ctx.Done():
	case <-c.ctx.Done():
	}
	c.guiPendingBytes.Add(-int64(len(body)))
	ticket.written(true)
	return false
}

func (c *wsConn) resyncConversationWindow(sub *conversationSub, meta guirpc.WindowReady, reason string) {
	frame := &protocol.ConversationResync{Ref: sub.ref, ViewID: sub.viewID, SourceEpoch: meta.SourceEpoch, Reason: reason}
	if frame.Validate() != nil {
		frame.Reason = "source_unavailable"
	}
	c.sendWindowFrame(sub, frame, 0, true, true)
}

func (c *wsConn) handleConversationApplied(a protocol.ConversationApplied) {
	if !c.conversationWindowCap.Load() {
		return
	}
	c.convMu.Lock()
	sub := c.convSubs[a.Ref]
	var window guirpc.ConversationWindow
	if sub != nil && sub.viewID == a.ViewID {
		window = sub.window
	}
	c.convMu.Unlock()
	if window != nil && sub.ctx.Err() == nil && window.Applied(a.SourceEpoch, a.CommitSeq) == nil {
		c.convCredit.applied(sub, a.CommitSeq)
	}
}
