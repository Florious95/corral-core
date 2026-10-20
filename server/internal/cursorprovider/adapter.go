package cursorprovider

// @consumes internal/cursoracp
// @contract
// @pre The host authorizes one session/workspace, native stream and disclosure policy.
// @post Initialize/auth/new-or-load precede Ready; one active prompt is persisted and fenced.
// @err Lost/protocol/projection failures are terminal and preserve unknown effects/history.
// @inv A viewer disconnect never cancels this host-owned instance; no model/process launch here.

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/agentmirror/agentmirror/internal/cursoracp"
)

// State is the 1.1 internal ProviderState projection, not a new network route.
type State struct {
	SessionID        string  `json:"session_id"`
	InstanceID       string  `json:"instance_id"`
	State            string  `json:"state"`
	Reason           string  `json:"reason"`
	AwaitingApproval bool    `json:"awaiting_approval"`
	AwaitingInput    bool    `json:"awaiting_input"`
	ActiveTurnID     *string `json:"active_turn_id"`
}

// Manifest reports only implemented, observed native capabilities.
type Manifest struct {
	SessionID         string   `json:"session_id"`
	Provider          string   `json:"provider"`
	AdapterVersion    string   `json:"adapter_version"`
	ExecutableVersion string   `json:"executable_version"`
	NativeProtocol    string   `json:"native_protocol"`
	Capabilities      []string `json:"capabilities"`
	CommandRevision   *string  `json:"command_revision"`
	State             string   `json:"state"`
}

// TurnOperation is an internal durable operation, not the public CTR-03 wire type.
type TurnOperation struct {
	ID         string `json:"operation_id"`
	InstanceID string `json:"instance_id"`
	TurnID     string `json:"turn_id"`
	Digest     string `json:"digest"`
	Phase      string `json:"phase"`
	StopReason string `json:"stop_reason"`
}

// Event is an internal host projection notification. Future WS integration must
// apply the negotiated profile, Blob authorization and 16KiB network budget.
type Event struct {
	Kind      string         `json:"kind"`
	Card      *Card          `json:"card,omitempty"`
	State     *State         `json:"state,omitempty"`
	Operation *TurnOperation `json:"operation,omitempty"`
	Text      string         `json:"text,omitempty"`
	Role      string         `json:"role,omitempty"`
	TurnID    string         `json:"turn_id,omitempty"`
	Resource  *Blob          `json:"resource,omitempty"`
}

// Options contains only host-derived binding/authorization decisions. NewSession
// and NativeSessionID are mutually exclusive; load never falls back to create.
type Options struct {
	SessionID, Workspace, NativeSessionID string
	NewSession                            bool
	Store                                 *Store
	Disclosure                            Disclosure
	HasQuestionnaireResponder             func() bool
}

// Adapter is one native instance shared by all authorized viewers. Only explicit
// host disposal closes it; a phone unsubscribe must not invoke Close or Cancel.
type Adapter struct {
	mu               sync.Mutex
	notificationMu   sync.Mutex
	turnControlMu    sync.Mutex // admission/finalization/cancel writes; never acquired by callbacks
	ops              sync.WaitGroup
	client           *cursoracp.Client
	options          Options
	mapper           *Mapper
	interactions     *Interactions
	state            State
	manifest         Manifest
	nativeSession    string
	active           *TurnOperation
	startup          []cursoracp.Message
	startupBytes     int
	projectionErr    error
	promptWriteDone  chan struct{}
	promptHasWritten bool
	cancelScheduled  bool
	closing, closed  bool
	events           chan Event
	done             chan struct{}
}

// Start performs the complete bounded offline-testable native handshake. It
// consumes an already authorized transport, never starts a real model or logs in.
func Start(ctx context.Context, transport io.ReadWriteCloser, options Options) (*Adapter, error) {
	if transport == nil || options.Store == nil || options.Disclosure == nil || !validUUID(options.SessionID) || !filepath.IsAbs(options.Workspace) || options.NewSession == (options.NativeSessionID != "") {
		return nil, errors.New("cursor provider: invalid native binding options")
	}
	workspace := filepath.Clean(options.Workspace)
	var binding struct {
		Session   string `json:"session"`
		Workspace string `json:"workspace"`
	}
	if err := options.Store.load("session-binding", &binding); err == nil {
		if binding.Session != options.SessionID || binding.Workspace != workspace {
			return nil, ErrForbidden
		}
	} else if errors.Is(err, os.ErrNotExist) {
		binding.Session = options.SessionID
		binding.Workspace = workspace
		if err := options.Store.save("session-binding", binding); err != nil {
			return nil, err
		}
	} else {
		return nil, err
	}
	a := &Adapter{options: options, events: make(chan Event, 64), done: make(chan struct{})}
	a.state = State{SessionID: options.SessionID, InstanceID: uuid(), State: "Spawn", Reason: "created"}
	if !options.NewSession {
		a.state.Reason = "attached"
	}
	a.manifest = Manifest{SessionID: options.SessionID, Provider: "cursor", AdapterVersion: "1.1.0", NativeProtocol: "acp", Capabilities: []string{}, State: "Spawn"}
	a.ops.Add(1)
	defer a.ops.Done()
	assigned := make(chan struct{})
	client, err := cursoracp.NewClient(&observedStream{ReadWriteCloser: transport, written: a.promptWritten, guard: a.checkNativeWrite, responded: a.nativeReplyWritten}, cursoracp.ClientOptions{OnNotification: func(ctx context.Context, m cursoracp.Message) {
		select {
		case <-assigned:
			a.onNotification(ctx, m)
		case <-ctx.Done():
			<-assigned
			a.onNotification(ctx, m)
		}
	}, OnRequest: func(ctx context.Context, m cursoracp.Message) (json.RawMessage, *cursoracp.RPCError) {
		select {
		case <-assigned:
			return a.onRequest(ctx, m)
		case <-ctx.Done():
			<-assigned
			return a.onRequest(ctx, m)
		}
	}})
	if err != nil {
		transport.Close()
		close(a.events)
		close(a.done)
		return nil, err
	}
	a.client = client
	close(assigned)
	go a.watch()
	startupCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	fail := func(stage string, err error) (*Adapter, error) {
		a.mu.Lock()
		if a.projectionErr == nil {
			a.projectionErr = errors.New("cursor provider: startup failed at " + stage)
		}
		a.state.State = "Terminated"
		a.state.Reason = "startup_failed"
		a.mu.Unlock()
		a.client.Close()
		return a, errors.Join(errors.New("cursor provider: "+stage), err)
	}
	params, _ := json.Marshal(map[string]any{"protocolVersion": 1, "clientInfo": map[string]string{"name": "corral", "version": "1.1.0"}, "clientCapabilities": map[string]any{"fs": map[string]bool{"readTextFile": false, "writeTextFile": false}, "terminal": false}})
	result, err := client.Call(startupCtx, "initialize", params)
	if err != nil {
		return fail("initialize", err)
	}
	var initialize struct {
		ProtocolVersion int `json:"protocolVersion"`
		AgentInfo       struct {
			Version string `json:"version"`
		} `json:"agentInfo"`
		AgentCapabilities struct {
			LoadSession bool `json:"loadSession"`
		} `json:"agentCapabilities"`
		AuthMethods []struct {
			ID string `json:"id"`
		} `json:"authMethods"`
	}
	if json.Unmarshal(result, &initialize) != nil || initialize.ProtocolVersion != 1 {
		return fail("protocol version", cursoracp.ErrInvalidMessage)
	}
	a.mu.Lock()
	a.state.State = "Handshake"
	a.manifest.ExecutableVersion = preview(initialize.AgentInfo.Version, 128)
	a.mu.Unlock()
	login := false
	for _, method := range initialize.AuthMethods {
		if method.ID == "cursor_login" {
			login = true
		}
	}
	if !login {
		return fail("existing host login method unavailable", ErrForbidden)
	}
	if _, err := client.Call(startupCtx, "authenticate", json.RawMessage(`{"methodId":"cursor_login"}`)); err != nil {
		return fail("host-side login required", err)
	}
	method := "session/new"
	sessionParams := map[string]any{"cwd": workspace, "mcpServers": []any{}}
	if !options.NewSession {
		if !initialize.AgentCapabilities.LoadSession {
			return fail("native load unsupported", ErrForbidden)
		}
		method = "session/load"
		sessionParams["sessionId"] = options.NativeSessionID
	}
	params, _ = json.Marshal(sessionParams)
	result, err = client.Call(startupCtx, method, params)
	if err != nil {
		return fail(method, err)
	}
	var session struct {
		SessionID string `json:"sessionId"`
	}
	if json.Unmarshal(result, &session) != nil || session.SessionID == "" || len(session.SessionID) > 1024 || !options.NewSession && session.SessionID != options.NativeSessionID {
		return fail("native session identity", cursoracp.ErrInvalidMessage)
	}
	if err := client.FlushNotifications(startupCtx); err != nil {
		return fail("startup notification fence", err)
	}
	a.notificationMu.Lock()
	mapper, err := NewMapper(options.Store, options.SessionID, a.state.InstanceID, session.SessionID, options.Disclosure)
	if err == nil {
		a.mu.Lock()
		a.mapper = mapper
		a.nativeSession = session.SessionID
		a.mu.Unlock()
		var owner *Interactions
		owner, err = NewInteractions(mapper, a.emitCard)
		if err == nil {
			a.mu.Lock()
			a.interactions = owner
			a.mu.Unlock()
		}
	}
	if err == nil {
		a.mu.Lock()
		queued := a.startup
		a.startup = nil
		a.startupBytes = 0
		a.mu.Unlock()
		for _, message := range queued {
			if err = a.projectNotification(message); err != nil {
				break
			}
		}
	}
	a.notificationMu.Unlock()
	if err != nil {
		return fail("startup projection", err)
	}
	if err := a.client.Err(); err != nil {
		return fail("native transport", err)
	}
	a.mu.Lock()
	a.manifest.Capabilities = []string{"prompt", "abort"}
	if !options.NewSession {
		a.manifest.Capabilities = append(a.manifest.Capabilities, "resume")
	}
	a.state.State = "Ready"
	a.state.Reason = "handshake_ok"
	a.mu.Unlock()
	if err := a.emitState(); err != nil {
		return fail("ready publication", err)
	}
	return a, nil
}

func (a *Adapter) begin() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closing || a.closed {
		return cursoracp.ErrClosed
	}
	a.ops.Add(1)
	return nil
}

// Done closes after native loss and the Adapter's cooperative projections settle.
func (a *Adapter) Done() <-chan struct{} { return a.done }

// Events is a bounded internal host stream, not a per-phone Agent instance.
func (a *Adapter) Events() <-chan Event { return a.events }

// State returns a consistent instance snapshot with independently classified waits.
func (a *Adapter) State() State {
	a.mu.Lock()
	state := a.state
	interactions := a.interactions
	if state.ActiveTurnID != nil {
		state.ActiveTurnID = pointer(*state.ActiveTurnID)
	}
	a.mu.Unlock()
	if nativeErr := a.client.Err(); nativeErr != nil {
		state.State = "Terminated"
		if state.Reason != "startup_failed" {
			state.Reason = terminalReason(nativeErr)
		}
		state.ActiveTurnID = nil
		return state
	}
	if interactions != nil {
		state.AwaitingApproval, state.AwaitingInput = interactions.Awaiting()
	}
	return state
}

// Manifest returns only currently implemented/observed capabilities.
func (a *Adapter) Manifest() Manifest {
	state := a.State()
	a.mu.Lock()
	defer a.mu.Unlock()
	m := a.manifest
	m.Capabilities = append([]string{}, m.Capabilities...)
	m.State = state.State
	return m
}

// Err preserves a visible projection failure or native terminal cause.
func (a *Adapter) Err() error {
	a.mu.Lock()
	err := a.projectionErr
	a.mu.Unlock()
	if err != nil {
		return err
	}
	return a.client.Err()
}

// Close initiates host disposal, not a viewer unsubscribe or turn cancel. Wait
// on Done before closing the Store; it does not wait for a reentrant callback.
func (a *Adapter) Close() error { return a.client.Close() }
func (a *Adapter) emit(event Event) error {
	a.mu.Lock()
	if a.closed {
		a.mu.Unlock()
		return cursoracp.ErrClosed
	}
	select {
	case a.events <- event:
		a.mu.Unlock()
		return nil
	default:
		if a.projectionErr == nil {
			a.projectionErr = cursoracp.ErrBackpressure
		}
		a.mu.Unlock()
		a.client.Close()
		return cursoracp.ErrBackpressure
	}
}
func (a *Adapter) emitCard(card Card) error {
	switch card.Type {
	case "ThinkingCard":
		a.capability("thinking")
	case "QuestionnaireCard":
		a.capability("questionnaire")
	case "ApprovalDialog":
		a.capability("approve")
	}
	if err := checkCardSize(card); err != nil {
		return err
	}
	if err := a.options.Store.save("card:"+card.CardID, card); err != nil {
		return err
	}
	return a.emit(Event{Kind: "card", Card: &card})
}
func (a *Adapter) emitState() error {
	state := a.State()
	if err := a.options.Store.save("state:"+state.InstanceID, state); err != nil {
		return err
	}
	return a.emit(Event{Kind: "state", State: &state})
}
func (a *Adapter) failProjection(err error) {
	a.mu.Lock()
	if a.projectionErr == nil {
		a.projectionErr = err
	}
	a.mu.Unlock()
	a.client.Close()
}
func (a *Adapter) capability(value string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, v := range a.manifest.Capabilities {
		if v == value {
			return
		}
	}
	a.manifest.Capabilities = append(a.manifest.Capabilities, value)
}
func (a *Adapter) watch() {
	<-a.client.Done()
	a.mu.Lock()
	a.closing = true
	a.mu.Unlock()
	a.ops.Wait()
	if a.interactions != nil {
		a.interactions.TransportLost()
	}
	a.mu.Lock()
	active := a.active
	a.mu.Unlock()
	if active != nil && a.mapper != nil {
		card, err := a.mapper.FinishThought(active.TurnID, "interrupted", "transport_lost")
		if err == nil && card != nil {
			_ = a.emitCard(*card)
		}
	}
	a.mu.Lock()
	a.state.State = "Terminated"
	if a.state.Reason != "startup_failed" {
		a.state.Reason = "transport_lost"
		if errors.Is(a.client.Err(), cursoracp.ErrInvalidMessage) {
			a.state.Reason = "protocol_failed"
		} else if errors.Is(a.client.Err(), io.EOF) {
			a.state.Reason = "exited"
		}
	}
	a.state.ActiveTurnID = nil
	a.active = nil
	a.mu.Unlock()
	_ = a.emitState()
	a.mu.Lock()
	a.closed = true
	close(a.events)
	close(a.done)
	a.mu.Unlock()
}

// BeginPrompt durably admits one turn and returns a queryable pending operation
// immediately. The caller's short HTTP/context lifetime does not cancel the Agent.
func (a *Adapter) BeginPrompt(ctx context.Context, expectedInstanceID, operationID, text string) (TurnOperation, error) {
	if err := ctx.Err(); err != nil {
		return TurnOperation{}, err
	}
	if !validUUID(operationID) || text == "" || !utf8.ValidString(text) || len(text) > 16<<20 {
		return TurnOperation{}, cursoracp.ErrInvalidMessage
	}
	if err := a.begin(); err != nil {
		return TurnOperation{}, err
	}
	defer a.ops.Done()
	a.turnControlMu.Lock()
	defer a.turnControlMu.Unlock()
	if err := ctx.Err(); err != nil {
		return TurnOperation{}, err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if expectedInstanceID != a.state.InstanceID {
		return TurnOperation{}, ErrConflict
	}
	digest := hash([]byte(text))
	key := "prompt:" + a.options.SessionID + ":" + operationID
	var old TurnOperation
	if err := a.options.Store.load(key, &old); err == nil {
		if old.Digest != digest || old.InstanceID != expectedInstanceID {
			return TurnOperation{}, ErrConflict
		}
		return old, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return TurnOperation{}, err
	}
	if a.active != nil || a.state.State != "Ready" || a.client.Err() != nil {
		return TurnOperation{}, ErrConflict
	}
	params, _ := json.Marshal(map[string]any{"sessionId": a.nativeSession, "prompt": []map[string]string{{"type": "text", "text": text}}})
	if _, err := cursoracp.Encode(cursoracp.Message{ID: json.RawMessage(`"corral-18446744073709551615"`), Method: "session/prompt", Params: params}); err != nil {
		return TurnOperation{}, err
	}
	op := TurnOperation{ID: operationID, InstanceID: a.state.InstanceID, TurnID: uuid(), Digest: digest, Phase: "pending"}
	if err := a.options.Store.save(key, op); err != nil {
		return TurnOperation{}, err
	}
	current := op
	a.active = &current
	a.promptWriteDone = make(chan struct{})
	a.promptHasWritten = false
	a.cancelScheduled = false
	a.state.ActiveTurnID = pointer(op.TurnID)
	a.ops.Add(1)
	go func(snapshot TurnOperation) { defer a.ops.Done(); a.runPrompt(snapshot, text) }(op)
	return op, nil
}

// Operation reads a durable operation without resending it, including across loss.
func (a *Adapter) Operation(id string) (TurnOperation, error) {
	var op TurnOperation
	err := a.options.Store.load("prompt:"+a.options.SessionID+":"+id, &op)
	if err == nil {
		a.mu.Lock()
		replaced := op.InstanceID != a.state.InstanceID
		a.mu.Unlock()
		if replaced || a.client.Err() != nil {
			switch op.Phase {
			case "pending", "running", "cancelling", "finishing":
				op.Phase = "unknown"
			}
		}
	}
	return op, err
}
func (a *Adapter) saveOperation(op TurnOperation) error {
	return a.options.Store.save("prompt:"+a.options.SessionID+":"+op.ID, op)
}
func (a *Adapter) runPrompt(op TurnOperation, text string) {
	params, _ := json.Marshal(map[string]any{"sessionId": a.nativeSession, "prompt": []map[string]string{{"type": "text", "text": text}}})
	result, callErr := a.client.Call(context.Background(), "session/prompt", params)
	var nativeError *cursoracp.RPCError
	terminal := callErr == nil || errors.As(callErr, &nativeError)
	hadNativeResponse := terminal
	if terminal {
		a.mu.Lock()
		if a.active != nil && a.active.ID == op.ID {
			a.active.Phase = "finishing"
		}
		a.mu.Unlock()
		finishCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		fenceErr := a.client.FlushNotifications(finishCtx)
		cancel()
		if fenceErr != nil {
			callErr = fenceErr
			terminal = false
		}
	}
	a.mu.Lock()
	projectionErr := a.projectionErr
	matches := a.active != nil && a.active.ID == op.ID && a.state.InstanceID == op.InstanceID
	a.mu.Unlock()
	if !terminal || projectionErr != nil || !matches {
		op.Phase = "unknown"
		if !hadNativeResponse && !errors.Is(callErr, cursoracp.ErrOutcomeUnknown) {
			op.Phase = "not_executed"
		}
		a.mu.Lock()
		if a.active != nil && a.active.ID == op.ID {
			a.active.Phase = op.Phase
		}
		if err := a.saveOperation(op); err != nil && a.projectionErr == nil {
			a.projectionErr = err
		}
		a.mu.Unlock()
		_ = a.emit(Event{Kind: "operation", Operation: &op})
		a.client.Close()
		return
	}
	var response struct {
		StopReason string `json:"stopReason"`
	}
	if callErr == nil && (json.Unmarshal(result, &response) != nil || response.StopReason == "") {
		op.Phase = "unknown"
		if err := a.saveOperation(op); err != nil {
			a.failProjection(err)
			return
		}
		a.failProjection(cursoracp.ErrInvalidMessage)
		return
	}
	op.Phase = "completed"
	op.StopReason = response.StopReason
	thoughtState, thoughtReason := "completed", "turn_finished"
	if nativeError != nil {
		op.Phase = "failed"
		op.StopReason = "native_error"
		thoughtState, thoughtReason = "failed", "native_error"
	} else if response.StopReason == "cancelled" {
		thoughtState, thoughtReason = "cancelled", "user_cancel"
		if err := a.interactions.CancelTurn(op.TurnID); err != nil {
			a.failProjection(err)
			return
		}
	}
	card, err := a.mapper.FinishThought(op.TurnID, thoughtState, thoughtReason)
	if err != nil {
		a.failProjection(err)
		return
	}
	if card != nil {
		if err := a.emitCard(*card); err != nil {
			a.failProjection(err)
			return
		}
	}
	if nativeError != nil {
		raw, _ := json.Marshal(nativeError)
		if err := a.emitFallback("cursor.rpc_error", raw, "unsupported"); err != nil {
			a.failProjection(err)
			return
		}
	} else {
		switch response.StopReason {
		case "end_turn", "cancelled", "max_tokens", "max_turn_requests", "refusal":
		default:
			if err := a.emitFallback("cursor.stop_reason", result, "unsupported"); err != nil {
				a.failProjection(err)
				return
			}
		}
	}
	a.turnControlMu.Lock()
	a.mu.Lock()
	if err := a.saveOperation(op); err != nil {
		a.mu.Unlock()
		a.turnControlMu.Unlock()
		a.failProjection(err)
		return
	}
	a.active = nil
	a.state.ActiveTurnID = nil
	a.state.State = "Ready"
	a.state.Reason = "turn_finished"
	if response.StopReason == "cancelled" {
		a.state.Reason = "aborted"
	}
	a.mu.Unlock()
	a.turnControlMu.Unlock()
	if err := a.emit(Event{Kind: "operation", Operation: &op}); err != nil {
		a.failProjection(err)
		return
	}
	if err := a.emitState(); err != nil {
		a.failProjection(err)
	}
}

// Cancel durably admits one cancellation intent. It sends only after the prompt
// write, independently of this short caller context, and never fabricates stopped.
func (a *Adapter) Cancel(ctx context.Context, expectedInstanceID string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := a.begin(); err != nil {
		return err
	}
	defer a.ops.Done()
	a.mu.Lock()
	if expectedInstanceID != a.state.InstanceID || a.active == nil || a.active.Phase == "finishing" || a.active.Phase == "unknown" || a.active.Phase == "not_executed" || a.client.Err() != nil {
		a.mu.Unlock()
		return ErrConflict
	}
	if a.cancelScheduled {
		a.mu.Unlock()
		return nil
	}
	op := *a.active
	op.Phase = "cancelling"
	if err := a.saveOperation(op); err != nil {
		a.mu.Unlock()
		return err
	}
	a.active.Phase = "cancelling"
	a.cancelScheduled = true
	written := a.promptWriteDone
	a.ops.Add(1)
	a.mu.Unlock()
	go func() {
		defer a.ops.Done()
		select {
		case <-written:
		case <-a.client.Done():
			return
		}
		a.turnControlMu.Lock()
		defer a.turnControlMu.Unlock()
		a.mu.Lock()
		same := a.active != nil && a.active.ID == op.ID && a.active.Phase == "cancelling"
		a.mu.Unlock()
		if !same {
			return
		}
		params, _ := json.Marshal(map[string]string{"sessionId": a.nativeSession})
		_ = a.client.Notify(context.Background(), "session/cancel", params)
	}()
	return nil
}

// Decide applies the host-authorized interaction CAS, never raw native input.
func (a *Adapter) Decide(decision Decision, authority Authority) (Card, error) {
	if err := a.begin(); err != nil {
		return Card{}, err
	}
	defer a.ops.Done()
	previous := authority.Recheck
	authority.Recheck = func() error {
		if err := a.client.Err(); err != nil {
			return err
		}
		if previous != nil {
			return previous()
		}
		return nil
	}
	a.mu.Lock()
	owner := a.interactions
	a.mu.Unlock()
	if owner == nil {
		return Card{}, ErrConflict
	}
	return owner.Submit(decision, authority)
}

// Interaction returns the persisted read-only state, without answering it.
func (a *Adapter) Interaction(id string) (Card, error) {
	a.mu.Lock()
	owner := a.interactions
	a.mu.Unlock()
	if owner == nil {
		return Card{}, ErrConflict
	}
	return owner.Get(id)
}
