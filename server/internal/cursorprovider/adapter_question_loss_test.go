package cursorprovider

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/agentmirror/agentmirror/internal/cursoracp"
)

func TestAdapterQuestionnaireWireAndLegacyObserver(t *testing.T) {
	answered := make(chan json.RawMessage, 1)
	f := &nativeFixture{prompt: func(codec *cursoracp.Codec, m cursoracp.Message) {
		_ = codec.Write(cursoracp.Message{ID: json.RawMessage(`"native-question"`), Method: "cursor/ask_question", Params: json.RawMessage(`{"title":"Select","questions":[{"questionId":"q1","prompt":"Single","options":[{"optionId":"a","label":"A"}]},{"questionId":"q2","prompt":"Multiple","allowMultiple":true,"options":[{"optionId":"b","label":"B"},{"optionId":"c","label":"C"}]}]}`)})
		reply, err := codec.Read()
		if err != nil {
			return
		}
		answered <- reply.Result
		_ = codec.Write(cursoracp.Message{ID: m.ID, Result: json.RawMessage(`{"stopReason":"end_turn"}`)})
	}}
	a, err := startFixture(t, f, nil)
	if err != nil {
		t.Fatal(err)
	}
	op, err := a.BeginPrompt(context.Background(), a.State().InstanceID, uuid(), "fixture")
	if err != nil {
		t.Fatal(err)
	}
	var card Card
	timeout := time.NewTimer(3 * time.Second)
	defer timeout.Stop()
	for card.Type == "" {
		select {
		case event := <-a.Events():
			if event.Card != nil && event.Card.Type == "QuestionnaireCard" {
				card = *event.Card
			}
		case <-timeout.C:
			t.Fatal("questionnaire did not surface")
		}
	}
	old, err := a.ProjectForCapabilities(card, false, false)
	if err != nil || old.Type != "FallbackRawCard" {
		t.Fatal("legacy projection invalid")
	}
	select {
	case <-answered:
		t.Fatal("legacy observer cancelled a capable responder")
	default:
	}
	state := a.State()
	if !state.AwaitingInput || state.AwaitingApproval {
		t.Fatal("questionnaire was treated as approval")
	}
	q := card.Body.(QuestionnaireBody)
	answers := []Answer{}
	for _, question := range q.Questions {
		ids := []string{}
		for _, option := range question.Options {
			ids = append(ids, option.OptionID)
		}
		answers = append(answers, Answer{QuestionID: question.QuestionID, OptionIDs: ids})
	}
	if _, err := a.Decide(Decision{OperationID: uuid(), SessionID: state.SessionID, InteractionID: q.QuestionnaireID, ExpectedInstanceID: state.InstanceID, ExpectedRevision: card.Revision, Action: "answer", Answers: answers}, Authority{Input: true, CurrentWriter: true}); err != nil {
		t.Fatal(err)
	}
	final, _ := completedOperation(t, a, op.ID)
	if final.Phase != "completed" {
		t.Fatal("questionnaire turn failed")
	}
	select {
	case result := <-answered:
		var value map[string]any
		if json.Unmarshal(result, &value) != nil {
			t.Fatal("native answer malformed")
		}
	case <-timeout.C:
		t.Fatal("native answer missing")
	}
}
func TestAdapterEOFInterruptsCommittedThoughtAndDoesNotReplayPrompt(t *testing.T) {
	exit := make(chan struct{})
	f := &nativeFixture{exitAfterPrompt: true, prompt: func(codec *cursoracp.Codec, m cursoracp.Message) {
		_ = update(codec, map[string]any{"sessionUpdate": "agent_thought_chunk", "content": map[string]string{"type": "text", "text": "committed public prefix"}})
		<-exit
	}}
	a, err := startFixture(t, f, nil)
	if err != nil {
		t.Fatal(err)
	}
	op, err := a.BeginPrompt(context.Background(), a.State().InstanceID, uuid(), "fixture")
	if err != nil {
		t.Fatal(err)
	}
	seen := false
	timeout := time.NewTimer(3 * time.Second)
	defer timeout.Stop()
	for !seen {
		select {
		case event := <-a.Events():
			if event.Card != nil && event.Card.Type == "ThinkingCard" {
				seen = true
			}
		case <-timeout.C:
			t.Fatal("public prefix was not committed")
		}
	}
	close(exit)
	select {
	case <-a.Done():
	case <-timeout.C:
		t.Fatal("EOF did not terminate instance")
	}
	stored, err := a.Operation(op.ID)
	if err != nil || stored.Phase != "unknown" {
		t.Fatal("unclosed native request manufactured completion")
	}
	interrupted := false
	for event := range a.Events() {
		if event.Card != nil {
			if body, ok := event.Card.Body.(ThinkingBody); ok && body.State == "interrupted" {
				interrupted = true
			}
		}
	}
	if !interrupted || a.State().State != "Terminated" {
		t.Fatal("EOF did not preserve truthful public history")
	}
	if f.prompts.Load() != 1 {
		t.Fatal("unknown prompt was resent")
	}
}
