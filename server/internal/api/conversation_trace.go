package api

// conversation_trace.go separates physical WS failure causes from native/local GUI loss.
// @consumes internal/guitrace
// @contract
// @pre errors originate from the existing WS loops; no new deadline or lifecycle policy
// @post cause and active-frame numeric operands remain visible without message contents
// @err none
// @inv no payload scan, error text in logs, polling, second socket or retry

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/agentmirror/agentmirror/internal/guitrace"
	"github.com/coder/websocket"
)

type guiWriteObservation struct {
	bytes, typ int
	started    time.Time
}

func wsReadCause(err error) string {
	if errors.Is(err, context.DeadlineExceeded) {
		// coder v1.8.14 wraps the precise failing control operation; inspect only on failure.
		text := err.Error()
		if strings.Contains(text, "opPong") || strings.Contains(text, "opPing") {
			return "ws_control_write_deadline"
		}
		return "ws_read_deadline"
	}
	if websocket.CloseStatus(err) >= 0 {
		return "peer_close"
	}
	if errors.Is(err, context.Canceled) {
		return "ws_cancelled"
	}
	return "ws_read_error"
}

func (c *wsConn) dequeuedGUI(frame wsMsg) {
	if frame.guiBytes == 0 {
		return
	}
	left := c.guiPendingBytes.Add(-int64(frame.guiBytes))
	guitrace.Log(slog.LevelDebug, "gui_frame_dequeued", slog.String("layer", "ws"),
		slog.Uint64("connection_generation", c.id), slog.Int("frame_bytes", frame.guiBytes),
		slog.Int64("queue_age_ns", time.Since(perfOrigin).Nanoseconds()-frame.guiQueuedAt),
		slog.Int64("gui_outstanding_bytes", left), slog.Int("queue_count", len(c.sendCh)))
}

func (c *wsConn) traceReadFailure(err error) {
	fields := []slog.Attr{slog.Int64("gui_outstanding_bytes", c.guiPendingBytes.Load()), slog.String("layer", "ws"), slog.Uint64("connection_generation", c.id), slog.Int("close_code", int(websocket.CloseStatus(err))), slog.Int("queue_count", len(c.sendCh)), slog.Int("queue_count_limit", cap(c.sendCh))}
	if active := c.guiWrite.Load(); active != nil {
		fields = append(fields, slog.Int("active_frame_bytes", active.bytes), slog.Int("active_frame_type", active.typ), slog.Int64("active_write_elapsed_ms", time.Since(active.started).Milliseconds()), slog.Int64("data_write_deadline_ms", writeTimeout.Milliseconds()))
	}
	guitrace.Log(slog.LevelWarn, wsReadCause(err), fields...)
}
