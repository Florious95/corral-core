package api

// GUI results have a bounded nonblocking reader-side outlet; pressure cannot cancel healthy WS/TUI.
// @consumes internal/protocol
// @contract
// @pre a small complete control frame; writer owns completion of its shared credit ticket
// @post failed admission isolates GUI observers and emits scoped terminal notices when writer advances
// @err pending outcomes remain unconfirmed; no input/permission replay or automatic approval
// @inv normal+terminal controls together <=32/64KiB; terminal channel <=16; no goroutine per rejection

import (
	"encoding/json"
	"time"

	"github.com/agentmirror/agentmirror/internal/protocol"
)

func (c *wsConn) sendGUIControl(frame protocol.Typed) bool {
	body, err := protocol.MarshalFrame(frame)
	if err == nil && len(body) > protocol.ConversationLiveBytes {
		// Known correlated results (e.g. the legacy 2MiB session catalog) can fail locally.
		// Do not retire unrelated GUI refs just because one readonly result cannot fit16KiB.
		const reason = "主机结果未确认：结果超过单帧预算；不会自动重投输入"
		switch result := frame.(type) {
		case *protocol.ConversationSessions:
			failed := *result
			failed.OK, failed.Reason, failed.Sessions = false, reason, nil
			body, err = protocol.MarshalFrame(&failed)
		case *protocol.ConversationEvent:
			var response struct{ Type, ID, Command string }
			if json.Unmarshal(result.Event, &response) == nil && response.Type == "response" && response.ID != "" && len(response.ID) <= 64 && len(response.Command) <= 128 {
				failed := *result
				failed.Event, err = json.Marshal(map[string]any{"type": "response", "id": response.ID, "command": response.Command, "success": false, "error": reason})
				if err == nil {
					body, err = protocol.MarshalFrame(&failed)
				}
			}
		}
	}
	if err != nil || len(body) > protocol.ConversationLiveBytes {
		c.isolateGUI()
		return false
	}
	c.sendMu.RLock()
	if c.ctx.Err() != nil || c.catalogAborted.Load() || c.guiAborted.Load() {
		c.sendMu.RUnlock()
		return false
	}
	ticket := c.convCredit.reserve(nil, 0, len(body), true)
	if ticket == nil {
		c.sendMu.RUnlock()
		c.isolateGUI()
		return false
	}
	queue := c.guiControlCh
	if queue == nil {
		queue = c.sendCh
	} // small direct fixtures; production allocates before writer startup
	m := wsMsg{typ: wsText, data: body, guiBytes: len(body), guiQueuedAt: time.Since(perfOrigin).Nanoseconds(), guiCredit: ticket}
	c.guiPendingBytes.Add(int64(len(body)))
	queued := false
	select {
	case queue <- m:
		queued = true
	default:
	}
	if !queued {
		c.guiPendingBytes.Add(-int64(len(body)))
		ticket.written(true)
	}
	c.sendMu.RUnlock()
	if !queued {
		c.isolateGUI()
	}
	return queued
}
func (c *wsConn) isolateGUI() {
	if !c.guiAborted.CompareAndSwap(false, true) {
		return
	}
	c.convMu.Lock()
	subs := c.convSubs
	c.convSubs = make(map[string]*conversationSub)
	commands := c.convCommands
	c.convMu.Unlock()
	refs := map[string]bool{}
	for ref, sub := range subs {
		refs[ref] = true
		c.closeConversationSub(sub)
	}
	if commands != nil {
		for _, ref := range commands.stop() {
			refs[ref] = true
		}
	}
	// At most 8 subscription refs + 8 command refs. Only current canonical ref strings enter the lanes.
	for ref := range refs {
		body, err := protocol.MarshalFrame(&protocol.ConversationClosed{Ref: ref, Reason: protocol.ConversationLost})
		if err != nil {
			continue
		}
		ticket := c.convCredit.reserveTerminal(len(body))
		if ticket == nil {
			continue
		}
		queue := c.guiTerminalCh
		if queue == nil {
			queue = c.sendCh
		}
		c.sendMu.RLock()
		m := wsMsg{typ: wsText, data: body, guiBytes: len(body), guiQueuedAt: time.Since(perfOrigin).Nanoseconds(), guiCredit: ticket}
		c.guiPendingBytes.Add(int64(len(body)))
		queued := false
		if c.ctx.Err() == nil && !c.catalogAborted.Load() {
			select {
			case queue <- m:
				queued = true
			default:
			}
		}
		if !queued {
			c.guiPendingBytes.Add(-int64(len(body)))
			ticket.written(true)
		}
		c.sendMu.RUnlock()
	}
}
