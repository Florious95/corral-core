package guirpc

// The real Manager binds windowed transport only to verified native Pi; setup context owns no agent lifetime.
// @consumes internal/discovery
// @contract
// @pre discovered pane, explicit client view identity and negotiated windowed capability
// @post real marker/query F -> fixed prefix + typed suffix H, no get_messages/legacy Open on cold attach
// @err unsupported provider/source failure releases one observer and its cache only
// @inv native permission presence is reserved before startup; no second RPC process/socket or full replay

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"

	"github.com/agentmirror/agentmirror/internal/guitrace"

	"github.com/agentmirror/agentmirror/internal/discovery"
)

func (w *worker) releaseWindowObserver() {
	if w.windowObservers.Add(-1) == 0 {
		w.mu.Lock()
		if len(w.clients) == 0 && w.windowObservers.Load() == 0 {
			w.cancelInteractionsLocked("已离开会话，已安全取消")
		}
		w.mu.Unlock()
	}
}

func (w *worker) piSource(budget *windowCacheBudget) *piWindowSource {
	for {
		old := w.windowSource.Load()
		if old != nil {
			old.mu.Lock()
			valid := old.validLocked()
			old.mu.Unlock()
			if valid {
				return old
			}
		}
		fresh := newPiWindowSource(w, budget)
		if w.windowSource.CompareAndSwap(old, fresh) {
			if old != nil {
				old.invalidate()
			}
			return fresh
		}
	}
}

// ErrTerminalMode: the pane runs the agent's own TUI, which has no transcript window.
// The subscriber is served the live-only terminal stream instead (mode tui).
var ErrTerminalMode = errors.New("agent terminal UI has no conversation window")

func (m *Manager) OpenWindow(ctx context.Context, pane discovery.Pane, view string) (_ ConversationWindow, err error) {
	phase := "native_setup"
	defer func() {
		if err != nil && !errors.Is(err, ErrTerminalMode) {
			code := "native_setup"
			var local HistoryError
			if errors.As(err, &local) {
				code = string(local)
			}
			guitrace.Log(slog.LevelWarn, "window_open_failed", slog.String("phase", phase), slog.String("ref_hash", guitrace.Ref(refOf(pane))), slog.String("failure_code", code), slog.Bool("context_done", ctx.Err() != nil))
		}
	}()
	if len(view) != 32 || ctx.Err() != nil {
		return nil, HistoryError("source_unavailable")
	}
	s, err := m.sessionForView(ctx, pane, true)
	if err != nil {
		return nil, err
	}
	reserved := true
	defer func() {
		if reserved {
			s.w.releaseWindowObserver()
		}
	}()
	if err = s.awaitSwitch(ctx); err != nil {
		return nil, err
	}
	s.mu.Lock()
	process := s.process
	s.mu.Unlock()
	if process.Mode == ModeTUI {
		phase = "terminal_mode"
		return nil, ErrTerminalMode
	}
	if process.Provider != "pi" || process.Mode != ModeRPC {
		return nil, HistoryError("unsupported")
	}
	s.w.mu.Lock()
	stream := s.w.stream
	s.w.mu.Unlock()
	phase = "source_view"
	source := s.w.piSource(&m.windowBudget)
	v, err := source.newView(refOf(pane), view, stream, s.w.releaseWindowObserver)
	if err != nil {
		return nil, err
	}
	reserved = false
	accepted := false
	defer func() {
		if !accepted {
			v.Close()
		}
	}()
	// Only sanitized current permissions are seeded; no transcript or legacy replay is copied.
	s.w.mu.Lock()
	for _, entry := range s.w.history {
		if entry.kind != "extension_ui_request" {
			continue
		}
		if _, current := s.w.interactions[entry.key]; !current {
			continue
		}
		var record struct {
			Event json.RawMessage `json:"event"`
		}
		if json.Unmarshal(entry.line, &record) == nil {
			source.projected(record.Event, entry.kind)
		}
	}
	s.w.mu.Unlock()
	phase = "prefix_capture"
	capture, err := s.capturePiPrefix(ctx, &m.windowBudget, func(F uint64) (any, error) { return source.freeze(v, F) })
	if err != nil {
		return nil, err
	}
	defer capture.close()
	phase = "prefix_prepare"
	history, err := capture.prepare(view)
	if err != nil {
		return nil, err
	}
	v.history = history
	source.mu.Lock()
	if source.nativeEpoch == "" {
		source.nativeEpoch = capture.epoch
	}
	if !source.validLocked() || source.nativeEpoch != capture.epoch {
		source.mu.Unlock()
		return nil, HistoryError("stale_view")
	}
	identity := sha256.Sum256([]byte(capture.epoch + "\x1f" + source.owner.epoch))
	history.epoch = hex.EncodeToString(identity[:16])
	source.mu.Unlock()
	phase = "seal"
	if err := v.seal(ctx, history); err != nil {
		return nil, err
	}
	phase = "source_validation"
	v.meta.SessionID = capture.id
	if !v.Valid() {
		return nil, HistoryError("stale_view")
	}
	accepted = true
	return v, nil
}

// CommandTransport lets the bounded API actor wait for the actual native input/mode operation,
// not merely the local pipe's scanner accepting a line ahead of the operation.
type CommandTransport interface {
	CommandConversation(context.Context, discovery.Pane, string, json.RawMessage) error
}

func (m *Manager) CommandConversation(ctx context.Context, pane discovery.Pane, stream string, raw json.RawMessage) error {
	s, err := m.sessionFor(ctx, pane)
	if err != nil {
		return err
	}
	s.w.commandContext(ctx, raw, stream)
	return nil
}

// SwitchTransport runs a mode switch to completion for the API, which answers the
// client itself: a switch retires every window of the pane (source generation),
// including the one the request arrived on, so its result cannot ride that window.
type SwitchTransport interface {
	SwitchConversation(ctx context.Context, pane discovery.Pane, mode string, force bool) (map[string]any, error)
}

func (m *Manager) SwitchConversation(ctx context.Context, pane discovery.Pane, mode string, force bool) (map[string]any, error) {
	s, err := m.sessionFor(ctx, pane)
	if err != nil {
		return nil, err
	}
	return s.switchTo(mode, force)
}
