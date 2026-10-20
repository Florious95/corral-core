package cursorprovider

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"testing/synctest"

	"github.com/agentmirror/agentmirror/internal/cursoracp"
)

func TestAdapterDoesNotRebindQueuedThoughtToNextTurn(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		entered, release := make(chan struct{}), make(chan struct{})
		f := &nativeFixture{prompt: func(codec *cursoracp.Codec, m cursoracp.Message) {
			_ = update(codec, map[string]any{"sessionUpdate": "agent_thought_chunk", "content": map[string]string{"type": "text", "text": "old turn public fragment"}})
			_ = codec.Write(cursoracp.Message{ID: m.ID, Result: json.RawMessage(`{"stopReason":"end_turn"}`)})
		}}
		a, err := startFixture(t, f, func(options *Options) {
			options.Disclosure = func(kind string, raw json.RawMessage) bool {
				if kind == "cursor.agent_thought_chunk" {
					close(entered)
					<-release
				}
				return true
			}
		})
		if err != nil {
			t.Fatal(err)
		}
		defer a.Close()
		op, err := a.BeginPrompt(context.Background(), a.State().InstanceID, uuid(), "first fixture")
		if err != nil {
			t.Fatal(err)
		}
		<-entered
		synctest.Wait()
		if _, err := a.BeginPrompt(context.Background(), a.State().InstanceID, uuid(), "must not start yet"); !errors.Is(err, ErrConflict) {
			t.Fatal("next turn admitted before old notification commit")
		}
		if a.State().ActiveTurnID == nil || *a.State().ActiveTurnID != op.TurnID {
			t.Fatal("old fragment lost its original turn")
		}
		close(release)
		synctest.Wait()
		final, cards := completedOperation(t, a, op.ID)
		if final.Phase != "completed" {
			t.Fatal("fenced turn failed")
		}
		found := false
		for _, card := range cards {
			if body, ok := card.Body.(ThinkingBody); ok && body.State == "completed" {
				found = true
				if body.TurnID != op.TurnID {
					t.Fatal("queued fragment rebound to another turn")
				}
			}
		}
		if !found {
			t.Fatal("old thought fragment disappeared")
		}
	})
}

func TestAdapterCancellationNeedsNativeCancelledResult(t *testing.T) {
	cancelReceived := make(chan struct{})
	releaseResult := make(chan struct{})
	f := &nativeFixture{prompt: func(codec *cursoracp.Codec, m cursoracp.Message) {
		_ = update(codec, map[string]any{"sessionUpdate": "agent_thought_chunk", "content": map[string]string{"type": "text", "text": "still public"}})
		request, err := codec.Read()
		if err != nil || request.Method != "session/cancel" {
			return
		}
		close(cancelReceived)
		<-releaseResult
		_ = codec.Write(cursoracp.Message{ID: m.ID, Result: json.RawMessage(`{"stopReason":"cancelled"}`)})
	}}
	a, err := startFixture(t, f, nil)
	if err != nil {
		t.Fatal(err)
	}
	op, err := a.BeginPrompt(context.Background(), a.State().InstanceID, uuid(), "fixture")
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Cancel(context.Background(), a.State().InstanceID); err != nil {
		t.Fatal(err)
	}
	<-cancelReceived
	if a.State().ActiveTurnID == nil {
		t.Fatal("write receipt falsely marked turn stopped")
	}
	close(releaseResult)
	final, cards := completedOperation(t, a, op.ID)
	if final.StopReason != "cancelled" {
		t.Fatal("native cancellation reason lost")
	}
	cancelled := false
	for _, card := range cards {
		if body, ok := card.Body.(ThinkingBody); ok && body.State == "cancelled" {
			cancelled = true
		}
	}
	if !cancelled {
		t.Fatal("confirmed cancellation did not seal the public segment")
	}
}
