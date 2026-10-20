package cursorprovider

import (
	"bytes"
	"encoding/json"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/agentmirror/agentmirror/internal/cursoracp"
)

type bufferStream struct{ bytes.Buffer }

func (b *bufferStream) Close() error { return nil }

func TestDelayedQuestionAnswerRechecksDeadlineBeforeAnyWrite(t *testing.T) {
	i, cards, ctx, _ := interactionFixture(t)
	response := make(chan json.RawMessage, 1)
	go func() {
		r, _ := i.Handle(ctx, cursoracp.Message{ID: json.RawMessage(`0`), Method: "cursor/ask_question", Params: json.RawMessage(`{"questions":[{"id":"q","prompt":"Choose","options":[{"id":"a","label":"A"}]}]}`)}, uuid(), true)
		response <- r
	}()
	card := awaitCard(t, cards)
	body := card.Body.(QuestionnaireBody)
	d := Decision{OperationID: uuid(), SessionID: i.mapper.session, InteractionID: body.QuestionnaireID, ExpectedInstanceID: i.mapper.instance, ExpectedRevision: card.Revision, Action: "answer", Answers: []Answer{{QuestionID: body.Questions[0].QuestionID, OptionIDs: []string{body.Questions[0].Options[0].OptionID}}}}
	if _, err := i.Submit(d, Authority{Input: true, CurrentWriter: true}); err != nil {
		t.Fatal(err)
	}
	native := <-response
	i.mapper.now = func() time.Time { return time.Now().Add(3 * time.Minute) }
	destination := &bufferStream{}
	writer := &observedStream{ReadWriteCloser: destination, guard: i.checkNativeReply}
	message, _ := cursoracp.Encode(cursoracp.Message{ID: json.RawMessage(`0`), Result: native})
	if n, err := writer.Write(append(message, '\n')); n != 0 || !errors.Is(err, ErrInteractionExpired) || destination.Len() != 0 {
		t.Fatal("expired queued answer reached native stdin")
	}
	i.TransportLost()
	current, err := i.Get(body.QuestionnaireID)
	if err != nil {
		t.Fatal(err)
	}
	if current.Body.(QuestionnaireBody).NativeDelivery != "unknown" {
		t.Fatal("rejected write was presented as delivery confirmation")
	}
}
func TestReplyGuardRechecksAuthorityAndAllowsHostCancellation(t *testing.T) {
	i, cards, ctx, _ := interactionFixture(t)
	response := make(chan json.RawMessage, 1)
	var allowed atomic.Bool
	allowed.Store(true)
	go func() {
		r, _ := i.Handle(ctx, cursoracp.Message{ID: json.RawMessage(`"guard"`), Method: "cursor/create_plan", Params: json.RawMessage(`{"name":"P","plan":"Only synthetic content"}`)}, "", true)
		response <- r
	}()
	card := awaitCard(t, cards)
	body := card.Body.(ApprovalBody)
	if _, err := i.Submit(Decision{OperationID: uuid(), SessionID: i.mapper.session, InteractionID: body.ApprovalID, ExpectedInstanceID: i.mapper.instance, ExpectedRevision: card.Revision, Action: "allow_once"}, Authority{Approve: true, CurrentWriter: true, Recheck: func() error {
		if !allowed.Load() {
			return ErrForbidden
		}
		return nil
	}}); err != nil {
		t.Fatal(err)
	}
	result := <-response
	allowed.Store(false)
	if err := i.checkNativeReply(cursoracp.Message{ID: json.RawMessage(`"guard"`), Result: result}); !errors.Is(err, ErrForbidden) {
		t.Fatal("revoked authority was not rechecked at write")
	}
	if err := i.checkNativeReply(cursoracp.Message{ID: json.RawMessage(`"guard"`), Result: cancelledResponse()}); err != nil {
		t.Fatal("safe host cancellation was blocked")
	}
}
func TestPlanArchiveFailureIsTypedCancellationNotRPCFallback(t *testing.T) {
	i, _, ctx, _ := interactionFixture(t)
	i.mapper.store.maxBytes = 0
	result, rpcErr := i.Handle(ctx, cursoracp.Message{ID: json.RawMessage(`1`), Method: "cursor/create_plan", Params: json.RawMessage(`{"name":"P","plan":"Cannot archive"}`)}, "", true)
	if rpcErr != nil || string(result) != string(cancelledResponse()) || !errors.Is(i.Err(), ErrResourceBudget) {
		t.Fatal("plan storage failure used vendor's unsafe RPC-error fallback")
	}
}
