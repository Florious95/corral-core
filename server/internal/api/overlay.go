package api

import (
	"time"

	"github.com/agentmirror/agentmirror/internal/protocol"
)

const defaultOverlayInterval = 100 * time.Millisecond

func (s *Server) unmarkOverlay() {
	if s.overlaySubscribers.Add(-1) <= 0 {
		s.overlaySubscribers.Store(0)
		if s.overlay != nil {
			s.overlay.Stop()
		}
	}
}

func (c *wsConn) handleOverlaySubscribe(req protocol.OverlaySubscribe) {
	// 已归档，2026-08-19 用户令暂不介入；展示不完全问题未修。
	// 接受合法 overlay_subscribe 以免客户端收到 invalid_field，但不 mark、
	// 不 attach、不起 scratch、不推 overlay_frame。
	c.s.log.Info("overlay: subscribe archived no-op",
		"requested", req.Socket,
		"cols", req.Cols,
		"rows", req.Rows,
	)
}

func (c *wsConn) handleOverlayUnsubscribe(protocol.OverlayUnsubscribe) {
	if c.overlayActive() {
		c.setOverlay(false, "", 0, 0)
		c.s.unmarkOverlay()
	}
}

func (c *wsConn) overlayActive() bool {
	c.overlayMu.Lock()
	defer c.overlayMu.Unlock()
	return c.overlayOn
}

func (c *wsConn) overlaySocket() string {
	c.overlayMu.Lock()
	defer c.overlayMu.Unlock()
	return c.overlaySock
}

func (c *wsConn) overlayView() (cols, rows uint16) {
	c.overlayMu.Lock()
	defer c.overlayMu.Unlock()
	return c.overlayCols, c.overlayRows
}

func (c *wsConn) setOverlay(on bool, sock string, cols, rows uint16) {
	c.overlayMu.Lock()
	defer c.overlayMu.Unlock()
	c.overlayOn = on
	if on {
		c.overlaySock = sock
		c.overlayCols = cols
		c.overlayRows = rows
	} else {
		c.overlaySock = ""
		c.overlayCols = 0
		c.overlayRows = 0
	}
}
