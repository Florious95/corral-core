package cursorprovider

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/agentmirror/agentmirror/internal/cursoracp"
)

type nativeFixture struct {
	authFail        bool
	loadMismatch    bool
	loadResult      json.RawMessage
	beforeLoad      func(*cursoracp.Codec)
	exitAfterPrompt bool
	prompts         atomic.Int64
	prompt          func(*cursoracp.Codec, cursoracp.Message)
}

func (f *nativeFixture) serve(peer net.Conn) {
	defer peer.Close()
	codec, _ := cursoracp.NewCodec(peer, peer, 0)
	for {
		m, err := codec.Read()
		if err != nil {
			return
		}
		var result json.RawMessage
		var rpcError *cursoracp.RPCError
		switch m.Method {
		case "initialize":
			result = json.RawMessage(`{"protocolVersion":1,"agentInfo":{"version":"fixture-no-model"},"agentCapabilities":{"loadSession":true},"authMethods":[{"id":"cursor_login"}]}`)
		case "authenticate":
			if f.authFail {
				rpcError = &cursoracp.RPCError{Code: -32000, Message: "Authentication required"}
			} else {
				result = json.RawMessage(`null`)
			}
		case "session/new":
			result = json.RawMessage(`{"sessionId":"native-session"}`)
		case "session/load":
			if f.beforeLoad != nil {
				f.beforeLoad(codec)
			}
			if f.loadResult != nil {
				result = f.loadResult
			} else if f.loadMismatch {
				result = json.RawMessage(`{"sessionId":"wrong-native-session"}`)
			} else {
				result = json.RawMessage(`{"sessionId":"native-session"}`)
			}
		case "session/prompt":
			f.prompts.Add(1)
			if f.prompt != nil {
				f.prompt(codec, m)
			} else {
				_ = codec.Write(cursoracp.Message{ID: m.ID, Result: json.RawMessage(`{"stopReason":"end_turn"}`)})
			}
			if f.exitAfterPrompt {
				return
			}
			continue
		default:
			result = json.RawMessage(`null`)
		}
		if codec.Write(cursoracp.Message{ID: m.ID, Result: result, Error: rpcError}) != nil {
			return
		}
	}
}
func startFixture(t *testing.T, f *nativeFixture, change func(*Options)) (*Adapter, error) {
	t.Helper()
	a, b := net.Pipe()
	store := testStore(t)
	options := Options{SessionID: uuid(), Workspace: filepath.Clean(t.TempDir()), NewSession: true, Store: store, Disclosure: func(string, json.RawMessage) bool { return true }, HasQuestionnaireResponder: func() bool { return true }}
	if change != nil {
		change(&options)
	}
	go f.serve(b)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	adapter, err := Start(ctx, a, options)
	if adapter != nil {
		t.Cleanup(func() {
			adapter.Close()
			select {
			case <-adapter.Done():
			case <-time.After(3 * time.Second):
				t.Error("adapter did not settle on Close")
			}
		})
	} else {
		a.Close()
	}
	return adapter, err
}
func update(codec *cursoracp.Codec, value any) error {
	params, _ := json.Marshal(map[string]any{"sessionId": "native-session", "update": value})
	return codec.Write(cursoracp.Message{Method: "session/update", Params: params})
}
func completedOperation(t *testing.T, a *Adapter, id string) (TurnOperation, []Card) {
	t.Helper()
	cards := []Card{}
	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	for {
		select {
		case event, ok := <-a.Events():
			if !ok {
				t.Fatalf("adapter terminated: %v", a.Err())
			}
			if event.Card != nil {
				cards = append(cards, *event.Card)
			}
			if event.Operation != nil && event.Operation.ID == id {
				return *event.Operation, cards
			}
		case <-timer.C:
			t.Fatalf("operation stalled: %+v %v", a.State(), a.Err())
		}
	}
}
func TestAdapterHandshakeToolThinkingAndDurableIdempotency(t *testing.T) {
	f := &nativeFixture{prompt: func(codec *cursoracp.Codec, m cursoracp.Message) {
		_ = update(codec, map[string]any{"sessionUpdate": "agent_thought_chunk", "content": map[string]string{"type": "text", "text": "public thought"}})
		_ = update(codec, map[string]any{"sessionUpdate": "tool_call", "toolCallId": "tool-1", "title": "shell", "status": "in_progress", "rawInput": 17})
		_ = update(codec, map[string]any{"sessionUpdate": "tool_call_update", "toolCallId": "tool-1", "status": "completed", "rawOutput": map[string]int{"exitCode": 7}})
		_ = update(codec, map[string]any{"sessionUpdate": "agent_message_chunk", "content": map[string]string{"type": "text", "text": "visible answer"}})
		_ = codec.Write(cursoracp.Message{ID: m.ID, Result: json.RawMessage(`{"stopReason":"end_turn"}`)})
	}}
	a, err := startFixture(t, f, nil)
	if err != nil {
		t.Fatal(err)
	}
	if a.State().State != "Ready" || a.Manifest().NativeProtocol != "acp" {
		t.Fatal("handshake not actually ready")
	}
	id := uuid()
	op, err := a.BeginPrompt(context.Background(), a.State().InstanceID, id, "fixture only")
	if err != nil {
		t.Fatal(err)
	}
	final, cards := completedOperation(t, a, id)
	if final.Phase != "completed" || final.StopReason != "end_turn" || a.State().ActiveTurnID != nil {
		t.Fatalf("turn outcome: %+v", final)
	}
	thought, failed := false, false
	for _, card := range cards {
		switch body := card.Body.(type) {
		case ThinkingBody:
			if body.TurnID == op.TurnID && body.State == "completed" {
				thought = true
			}
		case ToolBody:
			if body.Status == "failed" && body.ExitCode != nil && *body.ExitCode == 7 {
				failed = true
			}
		}
	}
	if !thought || !failed {
		t.Fatal("thinking/tool truth was lost across native terminal response")
	}
	replay, err := a.BeginPrompt(context.Background(), a.State().InstanceID, id, "fixture only")
	if err != nil || replay.TurnID != op.TurnID || f.prompts.Load() != 1 {
		t.Fatal("operation was replayed to native Agent")
	}
	if _, err := a.BeginPrompt(context.Background(), a.State().InstanceID, id, "different"); !errors.Is(err, ErrConflict) {
		t.Fatal("operation digest conflict accepted")
	}
}
func TestAdapterHostLoginAndLoadIdentityFailClosed(t *testing.T) {
	for _, scenario := range []string{"auth", "wrong-load", "valid-load"} {
		t.Run(scenario, func(t *testing.T) {
			f := &nativeFixture{authFail: scenario == "auth", loadMismatch: scenario == "wrong-load"}
			a, err := startFixture(t, f, func(o *Options) {
				if scenario != "auth" {
					o.NewSession = false
					o.NativeSessionID = "native-session"
				}
			})
			if scenario == "valid-load" {
				if err != nil || a.State().State != "Ready" {
					t.Fatal("valid load rejected")
				}
			} else {
				if err == nil || a == nil || a.State().State != "Terminated" {
					t.Fatal("invalid login/load was called ready")
				}
			}
		})
	}
}
func TestAdapterPermissionReplyAndTypedNativeResult(t *testing.T) {
	f := &nativeFixture{prompt: func(codec *cursoracp.Codec, m cursoracp.Message) {
		_ = update(codec, map[string]any{"sessionUpdate": "tool_call", "toolCallId": "permission-tool", "title": "fixture", "status": "pending"})
		_ = codec.Write(cursoracp.Message{ID: json.RawMessage(`0`), Method: "session/request_permission", Params: json.RawMessage(`{"toolCall":{"toolCallId":"permission-tool","title":"Fixture command"},"options":[{"optionId":"opaque-allow","kind":"allow_once"},{"optionId":"opaque-deny","kind":"reject_once"}]}`)})
		reply, err := codec.Read()
		if err != nil || reply.Method != "" {
			return
		}
		_ = update(codec, map[string]any{"sessionUpdate": "tool_call_update", "toolCallId": "permission-tool", "status": "completed", "rawOutput": map[string]int{"exitCode": 0}})
		_ = codec.Write(cursoracp.Message{ID: m.ID, Result: json.RawMessage(`{"stopReason":"end_turn"}`)})
	}}
	a, err := startFixture(t, f, nil)
	if err != nil {
		t.Fatal(err)
	}
	id := uuid()
	if _, err := a.BeginPrompt(context.Background(), a.State().InstanceID, id, "fixture"); err != nil {
		t.Fatal(err)
	}
	var approval Card
	timer := time.NewTimer(3 * time.Second)
	defer timer.Stop()
	for approval.Type == "" {
		select {
		case event := <-a.Events():
			if event.Card != nil && event.Card.Type == "ApprovalDialog" {
				approval = *event.Card
			}
		case <-timer.C:
			t.Fatal("permission request did not surface")
		}
	}
	state := a.State()
	if !state.AwaitingApproval || state.AwaitingInput {
		t.Fatal("permission classified as questionnaire")
	}
	body := approval.Body.(ApprovalBody)
	selected, err := a.Decide(Decision{OperationID: uuid(), SessionID: state.SessionID, ExpectedInstanceID: state.InstanceID, InteractionID: body.ApprovalID, ExpectedRevision: approval.Revision, Action: "allow_once"}, Authority{Approve: true, CurrentWriter: true})
	if err != nil || selected.Body.(ApprovalBody).State != "pending" {
		t.Fatal("native delivery was confirmed on write/selection")
	}
	final, cards := completedOperation(t, a, id)
	if final.Phase != "completed" {
		t.Fatal("permission turn failed")
	}
	confirmed := false
	for _, c := range cards {
		if b, ok := c.Body.(ApprovalBody); ok && b.State == "allow_once" {
			confirmed = true
		}
	}
	if !confirmed {
		t.Fatal("explicit correlated execution result did not confirm approval")
	}
}
