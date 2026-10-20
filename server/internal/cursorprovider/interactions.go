package cursorprovider

// @contract
// @pre Authority is supplied by the host, not decoded from a client body; IDs bind one instance.
// @post One durable decision wins; original native IDs/options remain private; timeout defaults cancel.
// @err Stale/expired/unauthorized/conflicting decisions cannot reach the native response.
// @inv A viewer downgrade never cancels another responder; writes are not native confirmation.

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/agentmirror/agentmirror/internal/cursoracp"
)

// Interaction errors are independent of any not-yet-implemented HTTP projection.
var (
	ErrInteractionResolved = errors.New("cursor provider: interaction resolved")
	ErrInteractionExpired  = errors.New("cursor provider: interaction expired")
	ErrConflict            = errors.New("cursor provider: revision/instance/operation conflict")
	ErrInvalidAnswer       = errors.New("cursor provider: invalid answer")
	ErrForbidden           = errors.New("cursor provider: forbidden")
)

// Decision carries only public identifiers and selected host-local options.
type Decision struct {
	OperationID        string   `json:"operation_id"`
	SessionID          string   `json:"session_id"`
	InteractionID      string   `json:"interaction_id"`
	ExpectedInstanceID string   `json:"expected_instance_id"`
	ExpectedRevision   string   `json:"expected_revision"`
	Action             string   `json:"action"`
	Answers            []Answer `json:"answers,omitempty"`
}

// Authority must be derived by the host's authenticated current-writer policy.
// Recheck is called at CAS and again before releasing the native reply.
type Authority struct {
	Input         bool
	Approve       bool
	CurrentWriter bool
	Recheck       func() error
}

type interactionRecord struct {
	Card          Card                         `json:"card"`
	Questionnaire *QuestionnaireBody           `json:"questionnaire"`
	Approval      *ApprovalBody                `json:"approval"`
	Kind          string                       `json:"kind"`
	TurnID        string                       `json:"turn_id"`
	ToolCallID    string                       `json:"tool_call_id"`
	NativeID      json.RawMessage              `json:"native_id"`
	AllowOption   string                       `json:"allow_option"`
	DenyOption    string                       `json:"deny_option"`
	QuestionIDs   map[string]string            `json:"question_ids"`
	OptionIDs     map[string]map[string]string `json:"option_ids"`
	Settled       bool                         `json:"settled"`
	Delivery      string                       `json:"delivery"`
	OperationID   string                       `json:"operation_id"`
	Digest        string                       `json:"digest"`
	Action        string                       `json:"action"`
	Response      json.RawMessage              `json:"response"`
}
type interactionWait struct {
	record  interactionRecord
	ready   chan struct{}
	recheck func() error
}

// Interactions owns up to sixteen reverse native requests, independent of viewers.
type Interactions struct {
	mu          sync.Mutex
	mapper      *Mapper
	publish     func(Card) error
	pending     map[string]*interactionWait
	unconfirmed map[string]struct{}
	replyGuards map[string]*interactionWait
	failure     error
}

// NewInteractions creates a bounded native interaction owner. It never replays
// responses from a preceding process/transport; stored decisions remain queryable.
func NewInteractions(mapper *Mapper, publish func(Card) error) (*Interactions, error) {
	if mapper == nil || publish == nil {
		return nil, errors.New("cursor provider: invalid interaction owner")
	}
	return &Interactions{mapper: mapper, publish: publish, pending: make(map[string]*interactionWait), unconfirmed: make(map[string]struct{}), replyGuards: make(map[string]*interactionWait)}, nil
}
func (i *Interactions) recordKey(id string) string { return i.mapper.key("interaction", id) }
func (i *Interactions) save(r interactionRecord) error {
	return i.mapper.store.save(i.recordKey(interactionID(r)), r)
}
func interactionID(r interactionRecord) string {
	if r.Questionnaire != nil {
		return r.Questionnaire.QuestionnaireID
	}
	return r.Approval.ApprovalID
}
func materialize(r interactionRecord) Card {
	card := r.Card
	if r.Questionnaire != nil {
		body := *r.Questionnaire
		body.Questions = append([]Question(nil), body.Questions...)
		for index := range body.Questions {
			body.Questions[index].Options = append([]QuestionOption(nil), body.Questions[index].Options...)
		}
		body.Answers = append([]Answer{}, body.Answers...)
		for index := range body.Answers {
			body.Answers[index].OptionIDs = append([]string{}, body.Answers[index].OptionIDs...)
		}
		card.Body = body
	} else {
		body := *r.Approval
		body.Choices = append([]string(nil), body.Choices...)
		card.Body = body
	}
	return card
}
func cancelledResponse() json.RawMessage {
	return json.RawMessage(`{"outcome":{"outcome":"cancelled"}}`)
}

// Get is a side-effect-free read; projecting it for an old reader never resolves it.
func (i *Interactions) Get(id string) (Card, error) {
	i.mu.Lock()
	defer i.mu.Unlock()
	var r interactionRecord
	if err := i.mapper.store.load(i.recordKey(id), &r); err != nil {
		return Card{}, err
	}
	return materialize(r), nil
}

// Handle processes the known native permission/plan/question methods. A false
// eligibleQuestionnaireResponder means no authorized response target exists,
// not merely that one old client or one disconnected WS is present.
func (i *Interactions) Handle(ctx context.Context, request cursoracp.Message, turnID string, eligibleQuestionnaireResponder bool) (json.RawMessage, *cursoracp.RPCError) {
	m := i.mapper
	if request.Method == "cursor/ask_question" && !validUUID(turnID) {
		i.publishFallback(request, "invalid")
		return cancelledResponse(), nil
	}
	if err := m.allowed(request.Method, request.Params); err != nil {
		i.recordFailure(err)
		return cancelledResponse(), nil
	}
	if len(request.Params) > 1<<20 {
		i.publishFallback(request, "oversized")
		return cancelledResponse(), nil
	}
	r, err := i.build(request, turnID)
	if err != nil {
		if !errors.Is(err, ErrInvalidAnswer) && !errors.Is(err, ErrForbidden) {
			i.mu.Lock()
			i.failure = err
			i.mu.Unlock()
		}
		i.publishFallback(request, "invalid")
		return cancelledResponse(), nil
	}
	i.mu.Lock()
	if len(i.pending) >= 16 || len(i.unconfirmed) >= 1024 {
		i.failure = ErrResourceBudget
		i.mu.Unlock()
		return cancelledResponse(), nil
	}
	id := interactionID(r)
	wait := &interactionWait{record: r, ready: make(chan struct{})}
	if err := i.save(r); err != nil {
		i.failure = err
		i.mu.Unlock()
		return cancelledResponse(), nil
	}
	i.pending[id] = wait
	i.replyGuards[nativeIDKey(request.ID)] = wait
	if r.Questionnaire != nil && !eligibleQuestionnaireResponder {
		if err := i.settleLocked(wait, "cancel", nil, "unavailable_client", cancelledResponse()); err != nil {
			i.failure = err
			delete(i.pending, id)
			i.mu.Unlock()
			return cancelledResponse(), nil
		}
	}
	card := materialize(wait.record)
	i.mu.Unlock()
	if err := i.publish(card); err != nil {
		i.recordFailure(err)
		i.lose(id)
		return cancelledResponse(), nil
	}
	deadline := expiry(r)
	timer := time.NewTimer(time.Until(deadline))
	defer timer.Stop()
	select {
	case <-wait.ready:
		i.mu.Lock()
		defer i.mu.Unlock()
		delete(i.pending, id)
		if wait.recheck != nil && wait.recheck() != nil {
			i.markUnknownLocked(wait)
			return cancelledResponse(), nil
		}
		return wait.record.Response, nil
	case <-timer.C:
		i.mu.Lock()
		defer i.mu.Unlock()
		if !wait.record.Settled {
			if err := i.settleLocked(wait, "cancel", nil, "timeout", cancelledResponse()); err != nil {
				i.failure = err
				delete(i.pending, id)
				return cancelledResponse(), nil
			}
			_ = i.publish(materialize(wait.record))
		}
		delete(i.pending, id)
		return wait.record.Response, nil
	case <-ctx.Done():
		i.lose(id)
		return cancelledResponse(), nil
	}
}
func expiry(r interactionRecord) time.Time {
	value := ""
	if r.Questionnaire != nil {
		value = r.Questionnaire.ExpiresAt
	} else {
		value = r.Approval.ExpiresAt
	}
	t, _ := time.Parse(time.RFC3339Nano, value)
	return t
}
func (i *Interactions) publishFallback(request cursoracp.Message, reason string) {
	card, err := i.mapper.Fallback(request.Method, request.Params, reason)
	if err == nil {
		err = i.publish(card)
	}
	if err != nil {
		i.recordFailure(err)
	}
}
func (i *Interactions) recordFailure(err error) {
	i.mu.Lock()
	if i.failure == nil {
		i.failure = err
	}
	i.mu.Unlock()
}

// Err reports a synchronous interaction projection/archive failure without provider payloads.
func (i *Interactions) Err() error { i.mu.Lock(); defer i.mu.Unlock(); return i.failure }

func (i *Interactions) build(request cursoracp.Message, turnID string) (interactionRecord, error) {
	m := i.mapper
	var params map[string]json.RawMessage
	if json.Unmarshal(request.Params, &params) != nil || params == nil {
		return interactionRecord{}, ErrInvalidAnswer
	}
	if raw := params["sessionId"]; present(raw) {
		var id string
		if json.Unmarshal(raw, &id) != nil || id != m.nativeSession {
			return interactionRecord{}, ErrForbidden
		}
	}
	expires := m.now().Add(120 * time.Second)
	if raw := params["expiresAt"]; present(raw) {
		var s string
		if json.Unmarshal(raw, &s) != nil {
			return interactionRecord{}, ErrInvalidAnswer
		}
		deadline, err := time.Parse(time.RFC3339Nano, s)
		if err != nil {
			return interactionRecord{}, ErrInvalidAnswer
		}
		if deadline.Before(expires) {
			expires = deadline
		}
	}
	r := interactionRecord{Kind: request.Method, NativeID: request.ID, Delivery: "not_sent", TurnID: turnID}
	switch request.Method {
	case "session/request_permission":
		var p struct {
			ToolCall struct {
				ToolCallID string `json:"toolCallId"`
				Title      string `json:"title"`
			} `json:"toolCall"`
			Options []struct {
				OptionID string `json:"optionId"`
				Kind     string `json:"kind"`
			} `json:"options"`
		}
		if json.Unmarshal(request.Params, &p) != nil || p.ToolCall.ToolCallID == "" {
			return r, ErrInvalidAnswer
		}
		r.ToolCallID = p.ToolCall.ToolCallID
		seen := map[string]bool{}
		for _, option := range p.Options {
			if option.OptionID == "" || seen[option.OptionID] {
				return r, ErrInvalidAnswer
			}
			seen[option.OptionID] = true
			switch option.Kind {
			case "allow_once":
				if r.AllowOption != "" {
					return r, ErrInvalidAnswer
				}
				r.AllowOption = option.OptionID
			case "reject_once":
				if r.DenyOption != "" {
					return r, ErrInvalidAnswer
				}
				r.DenyOption = option.OptionID
			}
		}
		if r.AllowOption == "" || r.DenyOption == "" {
			return r, ErrInvalidAnswer
		}
		scope := p.ToolCall.Title
		if scope == "" {
			scope = "Tool permission request"
		}
		r.Approval = &ApprovalBody{ApprovalID: uuid(), ScopeText: preview(scope, 1980) + " (full scope attached)", Choices: []string{"allow_once", "deny"}, ExpiresAt: stamp(expires), State: "pending"}
		blob, err := m.store.archive(request.Params, "application/json")
		if err != nil {
			return r, err
		}
		r.Card.RawResource = blob
	case "cursor/create_plan":
		var p struct {
			Name string `json:"name"`
			Plan string `json:"plan"`
		}
		if json.Unmarshal(request.Params, &p) != nil || p.Plan == "" {
			return r, ErrInvalidAnswer
		}
		r.Approval = &ApprovalBody{ApprovalID: uuid(), ScopeText: preview("Approve this plan only (execution permissions unchanged): "+p.Name, 2048), Choices: []string{"allow_once", "deny"}, ExpiresAt: stamp(expires), State: "pending"}
		blob, err := m.store.archive(request.Params, "application/json")
		if err != nil {
			return r, err
		}
		r.Card.RawResource = blob
	case "cursor/ask_question":
		var p struct {
			Title     string `json:"title"`
			Questions []struct {
				ID            string `json:"id"`
				QuestionID    string `json:"questionId"`
				Prompt        string `json:"prompt"`
				AllowMultiple bool   `json:"allowMultiple"`
				Required      *bool  `json:"required"`
				Options       []struct {
					ID       string `json:"id"`
					OptionID string `json:"optionId"`
					Label    string `json:"label"`
				} `json:"options"`
			} `json:"questions"`
		}
		if json.Unmarshal(request.Params, &p) != nil || len(p.Questions) < 1 || len(p.Questions) > 16 || utf8.RuneCountInString(p.Title) > 4096 {
			return r, ErrInvalidAnswer
		}
		r.Questionnaire = &QuestionnaireBody{QuestionnaireID: uuid(), InstanceID: m.instance, TurnID: turnID, Intro: preview(p.Title, 4096), Questions: []Question{}, State: "pending", NativeDelivery: "not_sent", ExpiresAt: stamp(expires), Answers: []Answer{}}
		r.QuestionIDs = map[string]string{}
		r.OptionIDs = map[string]map[string]string{}
		seenQuestions := map[string]bool{}
		for _, native := range p.Questions {
			id := native.ID
			if id == "" {
				id = native.QuestionID
			} else if native.QuestionID != "" && id != native.QuestionID {
				return r, ErrInvalidAnswer
			}
			if id == "" || seenQuestions[id] || native.Prompt == "" || utf8.RuneCountInString(native.Prompt) > 2048 || len(native.Options) < 1 || len(native.Options) > 32 {
				return r, ErrInvalidAnswer
			}
			seenQuestions[id] = true
			q := Question{QuestionID: uuid(), Prompt: native.Prompt, AllowMultiple: native.AllowMultiple, Required: true, Options: []QuestionOption{}}
			if native.Required != nil {
				q.Required = *native.Required
			}
			r.QuestionIDs[q.QuestionID] = id
			r.OptionIDs[q.QuestionID] = map[string]string{}
			seenOptions := map[string]bool{}
			for _, option := range native.Options {
				id := option.ID
				if id == "" {
					id = option.OptionID
				} else if option.OptionID != "" && id != option.OptionID {
					return r, ErrInvalidAnswer
				}
				if id == "" || seenOptions[id] || option.Label == "" || utf8.RuneCountInString(option.Label) > 512 {
					return r, ErrInvalidAnswer
				}
				seenOptions[id] = true
				publicID := uuid()
				q.Options = append(q.Options, QuestionOption{OptionID: publicID, Label: option.Label})
				r.OptionIDs[q.QuestionID][publicID] = id
			}
			r.Questionnaire.Questions = append(r.Questionnaire.Questions, q)
		}
	default:
		return r, ErrInvalidAnswer
	}
	var body any = r.Approval
	kind := "ApprovalDialog"
	if r.Questionnaire != nil {
		body = r.Questionnaire
		kind = "QuestionnaireCard"
	}
	resource := r.Card.RawResource
	if r.Questionnaire != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return r, err
		}
		resource, err = m.store.archive(raw, "application/json")
		if err != nil {
			return r, err
		}
	}
	card, err := m.newCard(kind, "User input requested", body)
	if err != nil {
		return r, err
	}
	card.RawResource = resource
	r.Card = card
	if err := checkCardSize(card); err != nil {
		return r, err
	}
	return r, nil
}

// Submit seals the user's intent once. The returned pending/unknown delivery is
// honest: returning a JSON-RPC response is not proof the native Agent consumed it.
func (i *Interactions) Submit(decision Decision, authority Authority) (Card, error) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if !authority.CurrentWriter || decision.SessionID != i.mapper.session || decision.ExpectedInstanceID != i.mapper.instance || !validUUID(decision.OperationID) {
		return Card{}, ErrForbidden
	}
	if authority.Recheck != nil {
		if err := authority.Recheck(); err != nil {
			return Card{}, err
		}
	}
	var stored interactionRecord
	if err := i.mapper.store.load(i.recordKey(decision.InteractionID), &stored); err != nil {
		return Card{}, err
	}
	if stored.Questionnaire != nil && !authority.Input || stored.Approval != nil && !authority.Approve {
		return Card{}, ErrForbidden
	}
	data, _ := json.Marshal(decision)
	digest := hash(data)
	var op struct {
		Digest string `json:"digest"`
		Target string `json:"target"`
	}
	opKey := i.mapper.key("operation", decision.OperationID)
	if err := i.mapper.store.load(opKey, &op); err == nil {
		if op.Digest != digest || op.Target != decision.InteractionID {
			return Card{}, ErrConflict
		}
		if stored.OperationID == decision.OperationID && stored.Settled {
			return materialize(stored), nil
		}
		return materialize(stored), cursoracp.ErrOutcomeUnknown
	} else if !errors.Is(err, os.ErrNotExist) {
		return Card{}, err
	}
	wait, ok := i.pending[decision.InteractionID]
	if !ok || stored.Settled {
		return Card{}, ErrInteractionResolved
	}
	if stored.Card.Revision != decision.ExpectedRevision {
		return Card{}, ErrConflict
	}
	if !i.mapper.now().Before(expiry(stored)) {
		return Card{}, ErrInteractionExpired
	}
	response, err := answerResponse(stored, decision)
	if err != nil {
		return Card{}, err
	}
	op.Digest = digest
	op.Target = decision.InteractionID
	if err := i.mapper.store.save(opKey, op); err != nil {
		return Card{}, err
	}
	wait.record.OperationID = decision.OperationID
	wait.record.Digest = digest
	wait.recheck = authority.Recheck
	if err := i.settleLocked(wait, decision.Action, decision.Answers, "user_"+decision.Action, response); err != nil {
		return Card{}, err
	}
	card := materialize(wait.record)
	if err := i.publish(card); err != nil {
		return Card{}, err
	}
	return card, nil
}

func answerResponse(r interactionRecord, d Decision) (json.RawMessage, error) {
	var outcome any
	if r.Questionnaire == nil {
		if d.Answers != nil {
			return nil, ErrInvalidAnswer
		}
		switch d.Action {
		case "allow_once":
			if r.Kind == "cursor/create_plan" {
				outcome = map[string]any{"outcome": "accepted"}
			} else {
				outcome = map[string]any{"outcome": "selected", "optionId": r.AllowOption}
			}
		case "deny":
			if r.Kind == "cursor/create_plan" {
				outcome = map[string]any{"outcome": "rejected", "reason": "User rejected plan"}
			} else {
				outcome = map[string]any{"outcome": "selected", "optionId": r.DenyOption}
			}
		default:
			return nil, ErrInvalidAnswer
		}
	} else {
		switch d.Action {
		case "skip", "cancel":
			if d.Answers != nil {
				return nil, ErrInvalidAnswer
			}
			value := "skipped"
			if d.Action == "cancel" {
				value = "cancelled"
			}
			outcome = map[string]any{"outcome": value}
		case "answer":
			if d.Answers == nil {
				return nil, ErrInvalidAnswer
			}
			seen := map[string]bool{}
			answers := []map[string]any{}
			questions := map[string]Question{}
			for _, q := range r.Questionnaire.Questions {
				questions[q.QuestionID] = q
			}
			for _, answer := range d.Answers {
				q, ok := questions[answer.QuestionID]
				if !ok || seen[answer.QuestionID] || !q.AllowMultiple && len(answer.OptionIDs) > 1 || q.Required && len(answer.OptionIDs) == 0 {
					return nil, ErrInvalidAnswer
				}
				seen[answer.QuestionID] = true
				selected := []string{}
				options := map[string]bool{}
				for _, id := range answer.OptionIDs {
					native, ok := r.OptionIDs[answer.QuestionID][id]
					if !ok || options[id] {
						return nil, ErrInvalidAnswer
					}
					options[id] = true
					selected = append(selected, native)
				}
				answers = append(answers, map[string]any{"questionId": r.QuestionIDs[answer.QuestionID], "selectedOptionIds": selected})
			}
			for _, q := range r.Questionnaire.Questions {
				if q.Required && !seen[q.QuestionID] {
					return nil, ErrInvalidAnswer
				}
			}
			outcome = map[string]any{"outcome": "answered", "answers": answers}
		default:
			return nil, ErrInvalidAnswer
		}
	}
	return json.Marshal(map[string]any{"outcome": outcome})
}

func (i *Interactions) settleLocked(wait *interactionWait, action string, answers []Answer, resolution string, response json.RawMessage) error {
	r := wait.record
	if r.Settled {
		return ErrInteractionResolved
	}
	r.Settled = true
	r.Action = action
	r.Response = response
	r.Delivery = "pending"
	if r.Questionnaire != nil {
		body := *r.Questionnaire
		r.Questionnaire = &body
		state := map[string]string{"answer": "answered", "skip": "skipped", "cancel": "cancelled"}[action]
		if resolution == "timeout" {
			state = "expired"
		}
		body.State = state
		body.NativeDelivery = "pending"
		body.Answers = append([]Answer(nil), answers...)
		for index := range body.Answers {
			body.Answers[index].OptionIDs = append([]string{}, body.Answers[index].OptionIDs...)
		}
		if body.Answers == nil {
			body.Answers = []Answer{}
		}
		now := stamp(i.mapper.now())
		body.ResolvedAt = &now
		body.Resolution = &resolution
	} else if resolution == "timeout" {
		body := *r.Approval
		r.Approval = &body
		body.State = "expired"
	}
	if err := i.mapper.revise(&r.Card); err != nil {
		return err
	}
	r.Card = materialize(r)
	if err := i.save(r); err != nil {
		return err
	}
	wait.record = r
	i.unconfirmed[interactionID(r)] = struct{}{}
	close(wait.ready)
	return nil
}
func (i *Interactions) markUnknownLocked(wait *interactionWait) {
	r := wait.record
	if r.Delivery == "unknown" {
		return
	}
	wasPending := !r.Settled
	if wasPending {
		r.Response = cancelledResponse()
		wait.record.Response = r.Response
		defer func() {
			if wait.ready != nil {
				close(wait.ready)
			}
		}()
	}
	r.Delivery = "unknown"
	delete(i.unconfirmed, interactionID(r))
	if r.Questionnaire != nil {
		b := *r.Questionnaire
		r.Questionnaire = &b
		b.NativeDelivery = "unknown"
		if !r.Settled {
			b.State = "cancelled"
			b.Resolution = pointer("stream_lost")
			b.ResolvedAt = pointer(stamp(i.mapper.now()))
		}
	}
	if r.Approval != nil && !r.Settled {
		b := *r.Approval
		r.Approval = &b
		b.State = "cancelled"
	}
	r.Settled = true
	if err := i.mapper.revise(&r.Card); err != nil {
		i.failure = err
		return
	}
	r.Card = materialize(r)
	if err := i.save(r); err != nil {
		i.failure = err
		return
	}
	wait.record = r
	if err := i.publish(r.Card); err != nil {
		i.failure = err
	}
}
func (i *Interactions) lose(id string) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if wait, ok := i.pending[id]; ok {
		i.markUnknownLocked(wait)
		delete(i.pending, id)
	}
}

// Confirm requires separately proven native delivery correlation. It never runs
// merely because a response was queued or transport.Write returned successfully.
func (i *Interactions) Confirm(id string) (Card, error) {
	i.mu.Lock()
	defer i.mu.Unlock()
	var r interactionRecord
	if err := i.mapper.store.load(i.recordKey(id), &r); err != nil {
		return Card{}, err
	}
	if !r.Settled {
		return Card{}, ErrConflict
	}
	r.Delivery = "confirmed"
	delete(i.unconfirmed, id)
	if r.Questionnaire != nil {
		r.Questionnaire.NativeDelivery = "confirmed"
	} else {
		if r.Action == "allow_once" {
			r.Approval.State = "allow_once"
		} else if r.Action == "deny" {
			r.Approval.State = "denied"
		}
	}
	if err := i.mapper.revise(&r.Card); err != nil {
		return Card{}, err
	}
	r.Card = materialize(r)
	if err := i.save(r); err != nil {
		return Card{}, err
	}
	return r.Card, i.publish(r.Card)
}
