package cursorprovider

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/agentmirror/agentmirror/internal/cursoracp"
)

func interactionFixture(t *testing.T) (*Interactions, chan Card, context.Context, context.CancelFunc) {
	t.Helper()
	cards := make(chan Card, 32)
	i, err := NewInteractions(testMapper(t), func(c Card) error { cards <- c; return nil })
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	return i, cards, ctx, cancel
}
func awaitCard(t *testing.T, cards <-chan Card) Card {
	t.Helper()
	select {
	case c := <-cards:
		return c
	case <-time.After(2 * time.Second):
		t.Fatal("interaction card missing")
		return Card{}
	}
}
func TestPermissionOpaqueSelectionAndConfirmation(t *testing.T) {
	i, cards, ctx, _ := interactionFixture(t)
	response := make(chan json.RawMessage, 1)
	go func() {
		r, e := i.Handle(ctx, cursoracp.Message{ID: json.RawMessage(`0`), Method: "session/request_permission", Params: json.RawMessage(`{"toolCall":{"toolCallId":"tool-1","title":"Run fixture"},"options":[{"optionId":"opaque-native-reject","kind":"reject_once"},{"optionId":"opaque-native-allow","kind":"allow_once"},{"optionId":"never-always","kind":"allow_always"}]}`)}, uuid(), true)
		if e != nil {
			response <- nil
		} else {
			response <- r
		}
	}()
	card := awaitCard(t, cards)
	body := card.Body.(ApprovalBody)
	d := Decision{OperationID: uuid(), SessionID: i.mapper.session, InteractionID: body.ApprovalID, ExpectedInstanceID: i.mapper.instance, ExpectedRevision: card.Revision, Action: "deny"}
	auth := Authority{Approve: true, CurrentWriter: true}
	chosen, err := i.Submit(d, auth)
	if err != nil {
		t.Fatal(err)
	}
	if chosen.Body.(ApprovalBody).State != "pending" {
		t.Fatal("queued response was called native confirmation")
	}
	select {
	case native := <-response:
		if !strings.Contains(string(native), "opaque-native-reject") || strings.Contains(string(native), "never-always") {
			t.Fatal("wrong opaque option")
		}
	case <-time.After(time.Second):
		t.Fatal("permission not answered")
	}
	replay, err := i.Submit(d, auth)
	if err != nil || replay.CardID != card.CardID {
		t.Fatal("idempotent retry failed")
	}
	d.OperationID = uuid()
	d.Action = "allow_once"
	if _, err := i.Submit(d, auth); !errors.Is(err, ErrInteractionResolved) {
		t.Fatalf("second decision allowed: %v", err)
	}
	confirmed, err := i.Confirm(body.ApprovalID)
	if err != nil || confirmed.Body.(ApprovalBody).State != "denied" {
		t.Fatal("correlated native result not projected")
	}
}
func TestQuestionnaireOldViewerDoesNotCancelAndAnswersValidate(t *testing.T) {
	i, cards, ctx, _ := interactionFixture(t)
	response := make(chan json.RawMessage, 1)
	go func() {
		r, _ := i.Handle(ctx, cursoracp.Message{ID: json.RawMessage(`"native-q"`), Method: "cursor/ask_question", Params: json.RawMessage(`{"title":"Choose","questions":[{"id":"native-1","prompt":"Single","options":[{"id":"a","label":"A"},{"id":"b","label":"B"}],"allowMultiple":false},{"id":"native-2","prompt":"Multiple","options":[{"id":"c","label":"C"},{"id":"d","label":"D"}],"allowMultiple":true}]}`)}, uuid(), true)
		response <- r
	}()
	card := awaitCard(t, cards)
	body := card.Body.(QuestionnaireBody)
	old, err := i.mapper.ProjectForCapabilities(card, false, false)
	if err != nil || old.Type != "FallbackRawCard" {
		t.Fatal("legacy projection missing")
	}
	select {
	case <-response:
		t.Fatal("old reader cancelled eligible new reader")
	default:
	}
	d := Decision{OperationID: uuid(), SessionID: i.mapper.session, InteractionID: body.QuestionnaireID, ExpectedInstanceID: i.mapper.instance, ExpectedRevision: card.Revision, Action: "answer", Answers: []Answer{{QuestionID: body.Questions[0].QuestionID, OptionIDs: []string{body.Questions[0].Options[0].OptionID, body.Questions[0].Options[1].OptionID}}}}
	auth := Authority{Input: true, CurrentWriter: true}
	if _, err := i.Submit(d, auth); !errors.Is(err, ErrInvalidAnswer) {
		t.Fatalf("invalid single selection accepted: %v", err)
	}
	d.Answers = []Answer{{QuestionID: body.Questions[0].QuestionID, OptionIDs: []string{body.Questions[0].Options[1].OptionID}}, {QuestionID: body.Questions[1].QuestionID, OptionIDs: []string{body.Questions[1].Options[0].OptionID, body.Questions[1].Options[1].OptionID}}}
	chosen, err := i.Submit(d, auth)
	if err != nil {
		t.Fatal(err)
	}
	b := chosen.Body.(QuestionnaireBody)
	if b.State != "answered" || b.NativeDelivery != "pending" {
		t.Fatal("human/native states conflated")
	}
	select {
	case native := <-response:
		var got map[string]any
		if json.Unmarshal(native, &got) != nil || !strings.Contains(string(native), "native-2") || !strings.Contains(string(native), `"b"`) {
			t.Fatal("native answer mapping failed")
		}
	case <-time.After(time.Second):
		t.Fatal("question not answered")
	}
}
func TestQuestionnaireUnavailableAndExpiredDoNotApprove(t *testing.T) {
	i, cards, ctx, cancel := interactionFixture(t)
	req := cursoracp.Message{ID: json.RawMessage(`1`), Method: "cursor/ask_question", Params: json.RawMessage(`{"questions":[{"id":"q","prompt":"P","options":[{"id":"a","label":"A"}]}]}`)}
	response, _ := i.Handle(ctx, req, uuid(), false)
	card := awaitCard(t, cards)
	body := card.Body.(QuestionnaireBody)
	if body.State != "cancelled" || body.Resolution == nil || *body.Resolution != "unavailable_client" || string(response) != string(cancelledResponse()) {
		t.Fatal("unavailable responder did not cancel")
	}
	go i.Handle(ctx, req, uuid(), true)
	pending := awaitCard(t, cards)
	q := pending.Body.(QuestionnaireBody)
	i.mapper.now = func() time.Time { return time.Now().Add(3 * time.Minute) }
	d := Decision{OperationID: uuid(), SessionID: i.mapper.session, InteractionID: q.QuestionnaireID, ExpectedInstanceID: i.mapper.instance, ExpectedRevision: pending.Revision, Action: "skip"}
	if _, err := i.Submit(d, Authority{Input: true, CurrentWriter: true}); !errors.Is(err, ErrInteractionExpired) {
		t.Fatalf("expired answer accepted: %v", err)
	}
	cancel()
}
func TestPlanDenialIsNotMethodNotFound(t *testing.T) {
	i, cards, ctx, _ := interactionFixture(t)
	response := make(chan json.RawMessage, 1)
	go func() {
		r, _ := i.Handle(ctx, cursoracp.Message{ID: json.RawMessage(`4`), Method: "cursor/create_plan", Params: json.RawMessage(`{"name":"Fixture","plan":"Read-only plan"}`)}, uuid(), true)
		response <- r
	}()
	card := awaitCard(t, cards)
	body := card.Body.(ApprovalBody)
	_, err := i.Submit(Decision{OperationID: uuid(), SessionID: i.mapper.session, InteractionID: body.ApprovalID, ExpectedInstanceID: i.mapper.instance, ExpectedRevision: card.Revision, Action: "deny"}, Authority{Approve: true, CurrentWriter: true})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case got := <-response:
		if !strings.Contains(string(got), "rejected") || strings.Contains(string(got), "-32601") {
			t.Fatal("plan used dangerous unsupported fallback")
		}
	case <-time.After(time.Second):
		t.Fatal("plan request hung")
	}
}
