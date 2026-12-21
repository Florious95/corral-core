package guirpc

// The daemon observes native pane processes and bridges their standard I/O.
// It never launches an IPC worker in a pane. A mode switch replaces only the
// verified Pi process, resuming the exact session that Pi reported.
// @consumes internal/bridge
// @consumes internal/discovery
// @consumes internal/guitrace
// @contract
// @pre callers use discovered structural pane identities
// @post one shared bounded bridge per native Pi; shutdown leaves Pi alive
// @err startup, framing, identity and switch failures have bounded results
// @inv no private UDS, fixed-rate polling or private pane command

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"sync"
	"time"

	"github.com/agentmirror/agentmirror/internal/bridge"
	"github.com/agentmirror/agentmirror/internal/discovery"
	"github.com/agentmirror/agentmirror/internal/guitrace"
)

const agentStartupTimeout = 30 * time.Second
const switchReplyTimeout = 5 * time.Second
const maxBridges = 64

// Transport is the local daemon bridge boundary; Open's connection is an
// in-memory stream, not a filesystem endpoint or an agent lifecycle owner.
type Transport interface {
	Open(context.Context, discovery.Pane) (net.Conn, error)
	Detect(context.Context, discovery.Pane) string
	Available(string) bool
	Activity(string) string
	Prune(string, time.Time, map[string]struct{})
	Close()
}

// Manager owns demand-created bridges for observed native panes, not agents.
type Manager struct {
	mu              sync.Mutex
	ctx             context.Context
	cancel          context.CancelFunc
	sessions        map[string]*session
	identities      map[string]*identityEntry
	identityFlights map[string]*identityFlight
	identitySlots   chan struct{}
	verdicts        map[string]detectionVerdict // unbridged panes only, keyed by ref
	detectionCalls  sync.WaitGroup
	windowBudget    windowCacheBudget // shared by every native source and view
}

// NewManager constructs an idle bridge registry; no subprocess is launched.
func NewManager() *Manager {
	ctx, cancel := context.WithCancel(context.Background())
	return &Manager{ctx: ctx, cancel: cancel, sessions: make(map[string]*session),
		identities: make(map[string]*identityEntry), identityFlights: make(map[string]*identityFlight), verdicts: make(map[string]detectionVerdict),
		identitySlots: make(chan struct{}, 4)}
}

func refOf(p discovery.Pane) string { return p.Socket + "\x1f" + p.PaneID }

func (m *Manager) Available(ref string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	s := m.sessions[ref]
	return s != nil && s.ctx.Err() == nil
}

func (m *Manager) Activity(ref string) string {
	m.mu.Lock()
	s := m.sessions[ref]
	m.mu.Unlock()
	if s == nil || s.ctx.Err() != nil || s.w.currentMode() != ModeRPC {
		return ""
	}
	if s.w.busy() {
		return "working"
	}
	return "idle"
}

// Detect runs only on the existing listing cadence, never its own timer. It
// does not attach I/O until a GUI subscriber requests it.
func (m *Manager) Detect(ctx context.Context, p discovery.Pane) string {
	provider, _ := m.DetectMode(ctx, p)
	return provider
}

// agentRuntimes are the kernel command names a supported agent's own process runs as.
var agentRuntimes = map[string]bool{"node": true, "pi": true, "pi-rpc": true, "bun": true}

// DetectMode is Detect plus the verified foreground mode ("rpc" or "tui"), so a
// listing tells the client which surface the pane holds before it subscribes.
func (m *Manager) DetectMode(ctx context.Context, p discovery.Pane) (string, string) {
	if ctx.Err() != nil {
		return "", ""
	}
	ref := refOf(p)
	m.mu.Lock()
	if m.ctx.Err() != nil {
		m.mu.Unlock()
		return "", ""
	}
	m.detectionCalls.Add(1)
	defer m.detectionCalls.Done()
	s := m.sessions[ref]
	epoch := m.detectionEpochLocked(ref)
	if epoch.switching {
		delete(m.identities, ref)
	}
	m.mu.Unlock()
	if epoch.switching {
		s.mu.Lock()
		provider, mode := s.process.Provider, s.process.Mode
		s.mu.Unlock()
		if ctx.Err() != nil {
			return "", ""
		}
		return provider, mode
	}
	var fingerprint string
	if s == nil {
		// tmux names the foreground group's leader: a wrapper (team-agent's bash, `team-agent pi`)
		// when it runs the agent without exec, so the kernel's group membership decides then.
		agent, group := bridge.ForegroundGroup(p.PanePID, agentRuntimes)
		if !agent && !agentRuntimes[p.Command] {
			return "", ""
		}
		// The same processes in the same foreground group keep their verdict: an unchanged
		// pane costs two sysctls per listing, not a tmux and a ps exec.
		if verdict, ok := m.recallDetection(ref, group); ok {
			return verdict.provider, verdict.mode
		}
		fingerprint = group
	}
	defer m.releaseUnconsumedIdentity(ctx, identityKeyFor(p, epoch))
	entry, err := m.detectIdentity(ctx, p, epoch)
	// @inv Cancellation is unknown identity, never proof that a healthy bridge exited.
	if ctx.Err() != nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) || errors.Is(err, bridge.ErrTmuxTimeout) || errors.Is(err, errIdentityEpochChanged) {
		return "", ""
	}
	var process bridge.NativeProcess
	if entry != nil {
		process = entry.proof.Process()
	}
	m.mu.Lock()
	if ctx.Err() != nil || m.ctx.Err() != nil || m.detectionEpochLocked(ref) != epoch {
		m.mu.Unlock()
		return "", ""
	}
	var retired *session
	if s != nil {
		s.mu.Lock()
		s.w.mu.Lock()
		same := err == nil && process.PID == s.process.PID && process.Started == s.process.Started && process.Mode == s.process.Mode && process.Provider == s.process.Provider
		if ctx.Err() != nil || identityEpochWithSessionLocks(s) != epoch {
			s.w.mu.Unlock()
			s.mu.Unlock()
			m.mu.Unlock()
			return "", ""
		}
		// sessionForView registers before start has a process to compare.
		// A concurrent scan cannot infer a replacement from that zero PID.
		if (!same && epoch.pid != 0) || s.ctx.Err() != nil {
			delete(m.sessions, ref)
			delete(m.identities, ref)
			retired, s = s, nil
		}
		if retired != nil {
			retired.w.mu.Unlock()
			retired.mu.Unlock()
		} else {
			s.w.mu.Unlock()
			s.mu.Unlock()
		}
	}
	if err == nil && entry != nil {
		m.consumeIdentityLocked(ctx, entry)
	}
	m.mu.Unlock()
	if retired != nil {
		retired.cancel()
	}
	// Every verified Pi foreground is a conversation, in either mode: a
	// terminal UI is offered the in-pane switch to its structured agent.
	if ctx.Err() == nil && err == nil {
		m.rememberDetection(ref, fingerprint, process.Provider, process.Mode)
		return process.Provider, process.Mode
	}
	if ctx.Err() == nil && errors.Is(err, bridge.ErrNoNativeAgent) {
		m.rememberDetection(ref, fingerprint, "", "")
	}
	return "", ""
}

// detectionVerdict is a probed pane's result, valid while its foreground group is unchanged.
type detectionVerdict struct {
	fingerprint, provider, mode string
	at                          time.Time
}

// A verdict is re-probed at least this often even when the kernel sees no change.
const detectionVerdictTTL = time.Minute

func (m *Manager) recallDetection(ref, fingerprint string) (detectionVerdict, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	verdict, ok := m.verdicts[ref]
	return verdict, ok && fingerprint != "" && verdict.fingerprint == fingerprint && time.Since(verdict.at) < detectionVerdictTTL
}

func (m *Manager) rememberDetection(ref, fingerprint, provider, mode string) {
	if fingerprint == "" {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.verdicts) >= 4*identityCapacity {
		clear(m.verdicts)
	}
	m.verdicts[ref] = detectionVerdict{fingerprint: fingerprint, provider: provider, mode: mode, at: time.Now()}
}

// bridgedPiSessions maps each live structured Pi bridge to the session file its agent reported.
func (m *Manager) bridgedPiSessions() map[int]string {
	m.mu.Lock()
	sessions := make([]*session, 0, len(m.sessions))
	for _, s := range m.sessions {
		sessions = append(sessions, s)
	}
	m.mu.Unlock()
	known := map[int]string{}
	for _, s := range sessions {
		s.mu.Lock()
		process := s.process
		s.mu.Unlock()
		s.w.mu.Lock()
		file, mode := s.w.sessionFile, s.w.mode
		s.w.mu.Unlock()
		if s.ctx.Err() == nil && process.Provider == "pi" && process.PID > 1 && mode == ModeRPC && file != "" {
			known[process.PID] = file
		}
	}
	return known
}

func (m *Manager) sessionFor(ctx context.Context, p discovery.Pane) (*session, error) {
	return m.sessionForView(ctx, p, false)
}

// Window presence is reserved before native startup, so pending permission callbacks are not auto-cancelled.
func (m *Manager) sessionForView(ctx context.Context, p discovery.Pane, windowed bool) (*session, error) {
	ref := refOf(p)
	m.mu.Lock()
	for key, old := range m.sessions {
		if old.ctx.Err() != nil {
			delete(m.sessions, key)
		}
	}
	s := m.sessions[ref]
	if s == nil {
		if m.ctx.Err() != nil || len(m.sessions) >= maxBridges {
			m.mu.Unlock()
			return nil, errors.New("native bridge capacity unavailable")
		}
		live, cancel := context.WithCancel(m.ctx)
		s = &session{ctx: live, cancel: cancel, pane: p, created: time.Now(), bridge: bridge.NewPane(p.Socket, p.PaneID), ready: make(chan struct{}), done: make(chan struct{}), w: newWorker(nil), windowedCold: windowed}
		s.w.onSwitch = s.switchTo
		s.bridgedPi = m.bridgedPiSessions
		m.sessions[ref] = s
		// Reserve before starting the goroutine, not after startup has already emitted decisions.
		if windowed {
			s.w.windowObservers.Add(1)
		}
		go s.start()
	} else if windowed {
		s.w.windowObservers.Add(1)
	}
	m.mu.Unlock()
	accepted := false
	defer func() {
		if windowed && !accepted {
			s.w.releaseWindowObserver()
		}
	}()
	select {
	case <-s.ready:
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-m.ctx.Done():
		return nil, m.ctx.Err()
	}
	if s.err != nil {
		return nil, s.err
	}
	if s.ctx.Err() != nil {
		return nil, s.ctx.Err()
	}
	accepted = true
	return s, nil
}

func (m *Manager) Open(ctx context.Context, p discovery.Pane) (net.Conn, error) {
	s, err := m.sessionFor(ctx, p)
	if err != nil {
		return nil, err
	}
	if err := s.ensureLegacyHistory(ctx); err != nil {
		return nil, err
	}
	client, server := net.Pipe()
	go s.w.serve(s.ctx, server)
	return client, nil
}

// HandoffRefs identifies only the mode changes overlapped by an inventory.
// Callers may carry forward an already accepted Pi entry for these refs.
func (m *Manager) HandoffRefs(cwd string, before time.Time) []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	var refs []string
	for ref, s := range m.sessions {
		if (cwd == "" || s.pane.CWD == cwd) && s.ctx.Err() == nil {
			s.mu.Lock()
			if s.overlapsHandoffLocked(before) {
				refs = append(refs, ref)
			}
			s.mu.Unlock()
		}
	}
	return refs
}

func (s *session) overlapsHandoffLocked(before time.Time) bool {
	return s.switchDone != nil || s.switched.After(before)
}

// Prune retires refs absent from an accepted inventory, not from a partial
// scan of another workspace. A pane opened after the inventory started is
// not evidence of deletion. Cleanup finishes before its capacity is reused.
func (m *Manager) Prune(cwd string, before time.Time, keep map[string]struct{}) {
	m.mu.Lock()
	var retired []*session
	for ref, entry := range m.identities {
		if (cwd == "" || entry.key.cwd == cwd) && !entry.born.After(before) {
			if _, live := keep[ref]; !live {
				delete(m.identities, ref)
			}
		}
	}
	for ref, s := range m.sessions {
		if cwd != "" && s.pane.CWD != cwd {
			continue
		}
		if _, live := keep[ref]; live {
			continue
		}
		// A retained root can disappear from discovery between stop and
		// respawn. Only an inventory started after the handoff may evict it.
		// Lock order: manager -> session. Signal here, wait outside both.
		s.mu.Lock()
		if !s.created.After(before) && !s.overlapsHandoffLocked(before) {
			delete(m.sessions, ref)
			s.cancel()
			retired = append(retired, s)
		}
		s.mu.Unlock()
	}
	m.mu.Unlock()
	for _, s := range retired {
		<-s.done
	}
}

func (m *Manager) Close() {
	m.mu.Lock()
	m.cancel()
	m.mu.Unlock()
	m.detectionCalls.Wait()
	m.mu.Lock()
	sessions := m.sessions
	m.sessions = make(map[string]*session)
	clear(m.identities)
	flights := make([]*identityFlight, 0, len(m.identityFlights))
	for _, flight := range m.identityFlights {
		flights = append(flights, flight)
	}
	m.mu.Unlock()
	for _, flight := range flights {
		<-flight.done
	}
	for _, s := range sessions {
		s.cancel()
		<-s.done
	}
}

type contextInputFunc func(context.Context, []byte) error

func (f contextInputFunc) Write(raw []byte) (int, error) {
	return f.WriteContext(context.Background(), raw)
}
func (f contextInputFunc) WriteContext(ctx context.Context, raw []byte) (int, error) {
	if err := f(ctx, raw); err != nil {
		return 0, err
	}
	return len(raw), nil
}

type inputFunc func([]byte) error

func (f inputFunc) Write(raw []byte) (int, error) {
	if err := f(raw); err != nil {
		return 0, err
	}
	return len(raw), nil
}

type session struct {
	ctx            context.Context
	cancel         context.CancelFunc
	pane           discovery.Pane
	bridge         *bridge.Pane
	w              *worker
	ready          chan struct{}
	done           chan struct{}
	err            error // immutable after ready is closed
	mu             sync.Mutex
	process        bridge.NativeProcess
	switching      bool
	stopIO         func()
	hydrating      bool
	hydrationLost  bool
	replay         *worker // bounded native replay, never an agent/process owner
	pending        [][]byte
	pendingBytes   int
	pointsByToken  map[string]sessionPoint
	bridgedPi      func() map[int]string // other live RPC Pi bridges: pid -> reported session file
	switchDone     chan struct{}         // non-nil only during a mode switch (under mu)
	created        time.Time
	switched       time.Time // latest mode switch completion (under mu)
	windowedCold   bool      // immutable startup policy: no get_messages for a first windowed attachment
	legacyMu       sync.Mutex
	legacyHydrated bool // legacyMu; lazy compatibility hydration after a cold windowed startup
}

func (s *session) isSwitching() bool { s.mu.Lock(); defer s.mu.Unlock(); return s.switching }

// awaitSwitch lets a view opened mid-switch bind to the settled mode, never the outgoing process.
func (s *session) awaitSwitch(ctx context.Context) error {
	s.mu.Lock()
	done := s.switchDone
	s.mu.Unlock()
	if done == nil {
		return nil
	}
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-s.ctx.Done():
		return s.ctx.Err()
	}
}

func (s *session) start() {
	defer close(s.done)
	stopShutdown := context.AfterFunc(s.ctx, s.w.shutdown)
	defer stopShutdown()
	ctx, cancel := context.WithTimeout(s.ctx, agentStartupTimeout)
	defer cancel()
	process, err := s.waitProcess(ctx, "", 0)
	if err == nil && process.Mode == ModeTUI {
		// A terminal UI is observed, not attached: no native I/O until a switch.
		// Pi's TUI reports no session; its identity is resolved at switch time.
		s.mu.Lock()
		s.process = process
		s.mu.Unlock()
		s.w.mu.Lock()
		s.w.sessionID, s.w.mode = "", ModeTUI
		s.w.mu.Unlock()
	} else if err == nil {
		s.mu.Lock()
		s.process = process
		s.mu.Unlock()
		err = s.attachRPC(ctx)
	}
	s.err = err
	if err != nil {
		s.cancel()
	}
	close(s.ready)
	<-s.ctx.Done()
	s.detachRPC()
	s.w.shutdown()
}

func (s *session) waitProcess(ctx context.Context, mode string, previous int) (bridge.NativeProcess, error) {
	for {
		process, err := s.bridge.NativeAgent(ctx)
		if err == nil && (process.Mode == mode || (mode == "" && (process.Mode == ModeRPC || process.Mode == ModeTUI))) && process.PID != previous {
			return process, nil
		}
		select {
		case <-ctx.Done():
			return bridge.NativeProcess{}, ctx.Err()
		case <-time.After(50 * time.Millisecond):
		}
	}
}

func (s *session) detachRPC() {
	s.w.setInput(nil)
	s.mu.Lock()
	stop := s.stopIO
	s.stopIO = nil
	s.mu.Unlock()
	if stop != nil {
		stop()
	}
}

func (s *session) attachRPC(ctx context.Context) error {
	s.legacyMu.Lock()
	defer s.legacyMu.Unlock()
	s.legacyHydrated = false
	s.mu.Lock()
	process := s.process
	s.hydrating = !s.windowedCold
	s.hydrationLost = false
	s.pending = nil
	s.pendingBytes = 0
	s.mu.Unlock()
	chunks, loss, detach, err := s.bridge.SubscribeWithLoss(s.ctx)
	if err != nil {
		return err
	}
	nativeWrite, restore, err := s.bridge.RPCInputContext(s.ctx, process)
	if err != nil {
		detach()
		return err
	}
	live, stop := context.WithCancel(s.ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		reader := nativeRecordReader{w: s.w, limit: MaxRecord, accept: s.ingest, onDrop: func(size int64) {
			s.traceFailure("native_history_limit", slog.Int64("record_bytes", size), slog.Int("record_limit", MaxRecord))
		}}
		for {
			select {
			case <-live.Done():
				return
			case data, ok := <-chunks:
				if !ok {
					if live.Err() == nil {
						s.cancel()
					}
					return
				}
				if err := reader.feed(data); err != nil {
					s.traceFailure("native_record_limit", slog.Int("buffered_bytes", len(reader.buffer)), slog.Int("incoming_bytes", len(data)), slog.Int("record_limit", MaxRecord))
					s.cancel()
					return
				}
			case err, ok := <-loss:
				if ok && err != nil {
					s.cancel()
					return
				}
				loss = nil
			}
		}
	}()
	var once sync.Once
	s.mu.Lock()
	s.stopIO = func() {
		once.Do(func() {
			stop()
			detach()
			<-done
			restore()
		})
	}
	s.mu.Unlock()
	s.w.setInput(contextInputFunc(nativeWrite))
	deadline := agentStartupTimeout
	if end, ok := ctx.Deadline(); ok {
		deadline = time.Until(end)
	}
	if err = s.confirmState(deadline); err != nil {
		return err
	}
	if !s.windowedCold {
		if _, err = s.w.requestContext(ctx, map[string]any{"type": "get_session_stats"}, switchReplyTimeout); err != nil {
			return err
		}
	}
	if s.windowedCold {
		s.mu.Lock()
		for _, raw := range s.pending {
			s.w.ingest(raw)
		}
		s.pending, s.pendingBytes, s.hydrating = nil, 0, false
		s.mu.Unlock()
		return nil
	}
	return s.hydratePiHistory(ctx)
}

// A legacy client can attach later, without changing the existing window's source or cancelling native I/O.
func (s *session) ensureLegacyHistory(ctx context.Context) error {
	s.legacyMu.Lock()
	defer s.legacyMu.Unlock()
	s.mu.Lock()
	process := s.process
	s.mu.Unlock()
	if !s.windowedCold || s.legacyHydrated || process.Provider != "pi" || process.Mode != ModeRPC {
		return nil
	}
	s.mu.Lock()
	s.hydrating, s.hydrationLost = true, false
	s.mu.Unlock()
	return s.hydratePiHistory(ctx)
}

func (s *session) hydratePiHistory(ctx context.Context) (err error) {
	defer func() {
		if err != nil {
			s.mu.Lock()
			for _, raw := range s.pending {
				s.w.ingest(raw)
			}
			s.pending, s.pendingBytes, s.hydrating = nil, 0, false
			s.mu.Unlock()
		}
	}()
	messages, err := s.w.requestContext(ctx, map[string]any{"type": "get_messages"}, switchReplyTimeout)
	if err != nil {
		return err
	}
	var snapshot struct {
		Messages []json.RawMessage `json:"messages"`
	}
	if json.Unmarshal(messages, &snapshot) != nil {
		return errors.New("native Pi history unavailable")
	}
	// History comes from the official API, not rendered terminal text or a
	// guessed newest session file. Live events arriving during hydration follow.
	s.mu.Lock()
	if s.hydrationLost {
		s.mu.Unlock()
		return HistoryError("source_unavailable")
	}
	s.w.mu.Lock()
	var decisions []json.RawMessage
	if s.windowedCold {
		for _, retained := range s.w.history {
			if retained.kind != "extension_ui_request" {
				continue
			}
			if _, pending := s.w.interactions[retained.key]; !pending {
				continue
			}
			var record struct {
				Event json.RawMessage `json:"event"`
			}
			if json.Unmarshal(retained.line, &record) == nil {
				decisions = append(decisions, record.Event)
			}
		}
		s.w.resetReplayHistoryLocked()
	} else {
		s.w.resetHistory()
	}
	if s.w.seq > 0 {
		// The clients key messages by stream seq, not Pi timestamps. Clearing
		// server history alone would duplicate the pre-TUI transcript on replay.
		s.w.publish([]byte(`{"type":"session_reset"}`), entry{kind: "session_reset"}, true)
	}
	s.w.mu.Unlock()
	for _, msg := range snapshot.Messages {
		// Stored results have no live tool_execution_end to duplicate.
		// @inv live toolResult filtering stays unchanged
		var message routingMessage
		if json.Unmarshal(msg, &message) == nil && message.Role == "toolResult" {
			record, _ := projectHistoryEntry(piSessionEntry{Type: "message", Message: msg})
			s.w.ingest(record.event)
			continue
		}
		for _, kind := range []string{"message_start", "message_end"} {
			raw, _ := json.Marshal(map[string]any{"type": kind, "message": msg})
			s.w.ingest(raw)
		}
	}
	for _, raw := range s.pending {
		s.w.ingest(raw)
	}
	for _, decision := range decisions {
		var request struct {
			ID string `json:"id"`
		}
		_ = json.Unmarshal(decision, &request)
		s.w.mu.Lock()
		if _, pending := s.w.interactions[request.ID]; pending {
			s.w.publish(decision, entry{kind: "extension_ui_request", key: request.ID}, true)
		}
		s.w.mu.Unlock()
	}
	s.pending = nil
	s.pendingBytes = 0
	s.hydrating = false
	s.legacyHydrated = true
	s.mu.Unlock()
	return nil
}

// traceFailure takes no payload/path/error string; stream joins the local/WS ready records.
func (s *session) traceFailure(cause string, operands ...slog.Attr) {
	s.w.mu.Lock()
	stream := s.w.stream
	s.w.mu.Unlock()
	guitrace.Log(slog.LevelWarn, cause, append([]slog.Attr{slog.String("layer", "native"), slog.String("stream", stream)}, operands...)...)
}

func (s *session) ingest(raw []byte) {
	var h header
	if json.Unmarshal(raw, &h) != nil {
		return
	}
	s.w.inputGate.record(h, func(ordinal uint64) {
		if s.w.onNativeRecord != nil {
			s.w.onNativeRecord(ordinal, raw)
		}
		if source := s.w.windowSource.Load(); source != nil {
			source.observe(ordinal, h, raw)
		}
	})
	if h.Type == "response" && h.Command == "get_state" && h.Success != nil && *h.Success {
		s.mu.Lock()
		provider := s.process.Provider
		s.mu.Unlock()
		// Stamp the verified
		// CLI identity so a reused pane cannot retain an old provider in the UI.
		if provider == "pi" {
			var response map[string]json.RawMessage
			var state map[string]json.RawMessage
			if json.Unmarshal(raw, &response) == nil && json.Unmarshal(response["data"], &state) == nil && state != nil {
				state["agentProvider"] = json.RawMessage(`"pi"`)
				response["data"], _ = json.Marshal(state)
				raw, _ = json.Marshal(response)
			}
		}
	}
	if h.Type == "extension_ui_request" {
		switch h.Method {
		case "confirm", "select", "input", "editor", "permission":
			s.w.ingest(raw)
			return
		}
	}
	if h.Type == "response" && len(h.ID) >= len(internalID) && h.ID[:len(internalID)] == internalID {
		s.w.ingest(raw)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.hydrating {
		if s.replay != nil {
			s.replay.ingest(raw)
			return
		}
		if s.pendingBytes+len(raw) > maxHistoryBytes {
			s.traceFailure("hydration_limit", slog.Int("pending_bytes", s.pendingBytes), slog.Int("incoming_bytes", len(raw)), slog.Int("pending_limit", maxHistoryBytes))
			if s.w.windowObservers.Load() > 0 {
				// A failed legacy compatibility replay cannot retire another client's healthy window source.
				for _, pending := range s.pending {
					s.w.ingest(pending)
				}
				s.pending, s.pendingBytes, s.hydrating, s.hydrationLost = nil, 0, false, true
				s.w.ingest(raw)
			} else {
				s.cancel()
			}
			return
		}
		s.pending = append(s.pending, raw)
		s.pendingBytes += len(raw)
		return
	}
	s.w.ingest(raw)
}

// A missing state field is unknown, not idle. Never stop a native process on
// an incomplete or projected metadata reply.
func (s *session) confirmState(timeout time.Duration) error {
	return s.confirmStateContext(context.Background(), timeout)
}

func (s *session) confirmStateContext(ctx context.Context, timeout time.Duration) error {
	data, err := s.w.requestContext(ctx, map[string]any{"type": "get_state"}, timeout)
	if err != nil {
		return err
	}
	var state struct {
		Streaming  *bool `json:"isStreaming"`
		Compacting *bool `json:"isCompacting"`
		Pending    *int  `json:"pendingMessageCount"`
	}
	if json.Unmarshal(data, &state) != nil || state.Streaming == nil || state.Compacting == nil || state.Pending == nil {
		return errors.New("Pi 未报告完整任务状态，未置换")
	}
	return nil
}

func (s *session) switchTo(target string, force bool) (map[string]any, error) {
	if target != ModeRPC && target != ModeTUI {
		return nil, errors.New("unknown mode")
	}
	s.mu.Lock()
	if s.switching {
		s.mu.Unlock()
		return nil, errors.New("切换正在进行")
	}
	s.switching = true
	done := make(chan struct{})
	s.switchDone = done
	process := s.process
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.switching = false
		s.switched = time.Now()
		s.switchDone = nil
		close(done)
		s.mu.Unlock()
	}()
	s.w.setSwitching(true)
	defer s.w.setSwitching(false)
	ctx, cancel := context.WithTimeout(s.ctx, agentStartupTimeout+10*time.Second)
	defer cancel()
	current, err := s.bridge.NativeAgent(ctx)
	if err != nil || current.PID != process.PID || current.Started != process.Started {
		return nil, errors.New("Agent 进程身份已改变，未切换")
	}
	if target == current.Mode {
		return map[string]any{"mode": target}, nil
	}
	if current.Mode == ModeRPC {
		if err = s.confirmState(switchReplyTimeout); err != nil {
			return nil, err
		}
		if s.w.busy() {
			if !force {
				return map[string]any{"mode": current.Mode, "busy": true}, errors.New("当前任务正在运行")
			}
			if _, err = s.w.request(map[string]any{"type": "clear_queue"}, switchReplyTimeout); err != nil {
				return nil, err
			}
			if _, err = s.w.request(map[string]any{"type": "abort"}, switchReplyTimeout); err != nil {
				return nil, err
			}
			for s.w.busy() {
				if ctx.Err() != nil {
					return nil, errors.New("当前任务未能在时限内停止")
				}
				time.Sleep(50 * time.Millisecond)
				if err = s.confirmState(switchReplyTimeout); err != nil {
					return nil, err
				}
			}
		}
		if _, err = s.w.request(map[string]any{"type": "get_session_stats"}, switchReplyTimeout); err != nil {
			return nil, err
		}
	}
	s.w.mu.Lock()
	id, file := s.w.sessionID, s.w.sessionFile
	empty := s.w.totalMessages != nil && *s.w.totalMessages == 0
	s.w.mu.Unlock()
	// A TUI resolves from its launch and the store; one this bridge ran as RPC also
	// has the reported identity, kept unless the TUI has since moved (/new, /resume).
	bridged := id != "" && file != ""
	var terminal piTerminalIdentity
	if current.Mode == ModeTUI {
		reported := ""
		if bridged {
			reported = id
		}
		if terminal, err = s.resolvePiTerminal(ctx, current, reported); err != nil {
			return nil, err
		}
		if !bridged || terminal.id != id {
			id, file, empty = terminal.id, terminal.file, terminal.explicitID
		}
		// A shell-typed Pi erases its own argv: "nothing written" may also be a resumed
		// session shown but untouched. Starting a new one then needs the user's consent.
		if terminal.fresh && !force && len(current.Args) == 1 {
			return map[string]any{"mode": current.Mode, "busy": true}, errors.New("终端 Pi 的启动参数不可见，且启动后未写入会话；确认后将以新会话打开原生对话，原会话仍保留在历史中")
		}
	}
	if current.Mode == ModeTUI && !force && file != "" {
		_, statErr := os.Stat(file)
		if !(empty && os.IsNotExist(statErr)) && sessionBusy(file) {
			return map[string]any{"mode": current.Mode, "busy": true}, errors.New("当前任务正在运行")
		}
	}
	if !terminal.fresh && (id == "" || (file == "" && !terminal.explicitID)) {
		return nil, errors.New("会话没有可恢复的持久身份，未切换")
	}
	statErr := os.ErrNotExist
	if file != "" {
		_, statErr = os.Stat(file)
	}
	if !terminal.fresh && statErr != nil && !(os.IsNotExist(statErr) && empty) {
		return nil, errors.New("会话尚未持久化，未切换")
	}
	var selection []string
	switch {
	case terminal.fresh:
	case os.IsNotExist(statErr) && empty:
		// Pi creates the durable file lazily. Its official explicit-ID option
		// keeps an untouched empty session's UUID without inventing a file.
		selection = []string{"--session-id", id}
	default:
		selection = []string{"--session", file}
	}
	args, err := bridge.PiCommand(current, target, selection...)
	if err != nil {
		return nil, fmt.Errorf("Pi 启动参数无法保留，未切换：%v", err)
	}
	fail := func(stage string, err error) (map[string]any, error) {
		s.traceFailure("gui_switch_failed", slog.String("stage", stage),
			slog.Bool("session_canceled", s.ctx.Err() != nil),
			slog.Bool("deadline", errors.Is(ctx.Err(), context.DeadlineExceeded)),
			slog.Bool("tmux_timeout", errors.Is(err, bridge.ErrTmuxTimeout)))
		s.cancel()
		return nil, err
	}
	s.detachRPC()
	if err = s.bridge.ReplaceNativeAgent(ctx, current, s.pane.CWD, args); err != nil {
		return fail("replace", err)
	}
	next, err := s.waitProcess(ctx, target, current.PID)
	if err != nil {
		return fail("wait_process", errors.New("原生 Pi 启动未确认，面板已保留"))
	}
	if err = s.bridge.BindNativeLaunch(ctx, next); err != nil {
		return fail("bind_launch", err)
	}
	s.mu.Lock()
	s.process = next
	s.mu.Unlock()
	if target == ModeRPC {
		if err = s.attachRPC(ctx); err != nil {
			return fail("attach_rpc", err)
		}
		s.w.mu.Lock()
		same := terminal.fresh || s.w.sessionID == id
		s.w.mu.Unlock()
		if !same {
			return fail("session_id_mismatch", errors.New("恢复后会话身份不一致"))
		}
	}
	s.w.setMode(target)
	s.w.publishEvent(map[string]any{"type": "worker_mode", "mode": target}, false)
	return map[string]any{"mode": target}, nil
}

// sessionBusy examines only the exact previously reported durable session.
func sessionBusy(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return true
	}
	defer f.Close()
	const tail = 256 << 10
	if info, err := f.Stat(); err == nil && info.Size() > tail {
		_, _ = f.Seek(info.Size()-tail, io.SeekStart)
	}
	data, err := io.ReadAll(f)
	if err != nil {
		return true
	}
	lines := bytes.Split(bytes.TrimSpace(data), []byte{'\n'})
	for i := len(lines) - 1; i >= 0; i-- {
		var entry struct {
			Type    string `json:"type"`
			Message *struct {
				Role       string          `json:"role"`
				Content    json.RawMessage `json:"content"`
				StopReason string          `json:"stopReason"`
			} `json:"message"`
		}
		if json.Unmarshal(lines[i], &entry) != nil || entry.Type != "message" || entry.Message == nil {
			continue
		}
		if entry.Message.Role == "user" || entry.Message.Role == "toolResult" {
			return true
		}
		if entry.Message.Role == "assistant" {
			if entry.Message.StopReason == "toolUse" {
				return true
			}
			var content []struct {
				Type string `json:"type"`
			}
			_ = json.Unmarshal(entry.Message.Content, &content)
			for _, c := range content {
				if c.Type == "toolCall" {
					return true
				}
			}
			return false
		}
	}
	return false
}
