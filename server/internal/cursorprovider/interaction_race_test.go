package cursorprovider

import (
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/agentmirror/agentmirror/internal/cursoracp"
)

func TestQuestionnaireCASAndTransportUnknown(t *testing.T) {
	i, cards, ctx, _ := interactionFixture(t)
	replied := make(chan struct{})
	go func() {
		i.Handle(ctx, cursoracp.Message{ID: json.RawMessage(`"cas"`), Method: "cursor/ask_question", Params: json.RawMessage(`{"questions":[{"id":"q","prompt":"Pick","options":[{"id":"a","label":"A"}]}]}`)}, uuid(), true)
		close(replied)
	}()
	card := awaitCard(t, cards)
	body := card.Body.(QuestionnaireBody)
	base := Decision{OperationID: uuid(), SessionID: i.mapper.session, InteractionID: body.QuestionnaireID, ExpectedInstanceID: i.mapper.instance, ExpectedRevision: card.Revision, Action: "skip"}
	bad := base
	bad.Answers = []Answer{}
	if _, err := i.Submit(bad, Authority{Input: true, CurrentWriter: true}); !errors.Is(err, ErrInvalidAnswer) {
		t.Fatalf("skip accepted answers property: %v", err)
	}
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for _, action := range []string{"skip", "cancel"} {
		wg.Add(1)
		go func(action string) {
			defer wg.Done()
			d := base
			d.OperationID = uuid()
			d.Action = action
			_, err := i.Submit(d, Authority{Input: true, CurrentWriter: true})
			results <- err
		}(action)
	}
	wg.Wait()
	close(results)
	won := 0
	for err := range results {
		if err == nil {
			won++
		} else if !errors.Is(err, ErrInteractionResolved) {
			t.Fatal(err)
		}
	}
	if won != 1 {
		t.Fatal("CAS did not choose one decision")
	}
	select {
	case <-replied:
	case <-time.After(time.Second):
		t.Fatal("native reply hung")
	}
	i.TransportLost()
	latest, err := i.Get(body.QuestionnaireID)
	if err != nil {
		t.Fatal(err)
	}
	b := latest.Body.(QuestionnaireBody)
	if b.NativeDelivery != "unknown" || b.State == "pending" {
		t.Fatal("lost native delivery manufactured confirmation or erased user intent")
	}
}
func TestPublicQuestionMutationCannotRelaxRequiredValidation(t *testing.T) {
	i, cards, ctx, _ := interactionFixture(t)
	go i.Handle(ctx, cursoracp.Message{ID: json.RawMessage(`3`), Method: "cursor/ask_question", Params: json.RawMessage(`{"questions":[{"id":"q","prompt":"Required","options":[{"id":"a","label":"A"}]}]}`)}, uuid(), true)
	card := awaitCard(t, cards)
	body := card.Body.(QuestionnaireBody)
	body.Questions[0].Required = false
	_, err := i.Submit(Decision{OperationID: uuid(), SessionID: i.mapper.session, InteractionID: body.QuestionnaireID, ExpectedInstanceID: i.mapper.instance, ExpectedRevision: card.Revision, Action: "answer", Answers: []Answer{}}, Authority{Input: true, CurrentWriter: true})
	if !errors.Is(err, ErrInvalidAnswer) {
		t.Fatal("public view mutated native required semantics")
	}
}
