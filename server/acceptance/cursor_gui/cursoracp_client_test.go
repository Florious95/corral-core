package cursor_gui_test

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/agentmirror/agentmirror/internal/cursoracp"
)

type clientPair struct {
	client *cursoracp.Client
	server *cursoracp.Codec
	left   net.Conn
	right  net.Conn
}

func makeClientPair(t *testing.T, options cursoracp.ClientOptions) clientPair {
	t.Helper()
	left, right := net.Pipe()
	client, err := cursoracp.NewClient(left, options)
	if err != nil {
		left.Close()
		right.Close()
		t.Fatal(err)
	}
	server, err := cursoracp.NewCodec(right, right, 0)
	if err != nil {
		client.Close()
		right.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = client.Close()
		_ = right.Close()
	})
	return clientPair{client: client, server: server, left: left, right: right}
}

func TestDuplexClientCallInitializeAndNativeRPCError(t *testing.T) {
	pair := makeClientPair(t, cursoracp.ClientOptions{})
	params := json.RawMessage(`{"protocolVersion":1,"clientCapabilities":{},"clientInfo":{"name":"blind","version":"1"}}`)
	callResult := make(chan struct {
		value json.RawMessage
		err   error
	}, 1)
	go func() {
		value, err := pair.client.Call(context.Background(), "initialize", params)
		callResult <- struct {
			value json.RawMessage
			err   error
		}{value, err}
	}()
	request, err := pair.server.Read()
	if err != nil {
		t.Fatal(err)
	}
	if request.Method != "initialize" || len(request.ID) == 0 || request.Params == nil {
		t.Fatalf("request = %+v", request)
	}
	result := json.RawMessage(`{"protocolVersion":1,"agentCapabilities":{},"authMethods":[]}`)
	if err := pair.server.Write(cursoracp.Message{JSONRPC: "2.0", ID: request.ID, Result: result}); err != nil {
		t.Fatal(err)
	}
	select {
	case got := <-callResult:
		if got.err != nil || string(got.value) != string(result) {
			t.Fatalf("Call result=%s err=%v", got.value, got.err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("initialize Call timed out")
	}

	errorResult := make(chan error, 1)
	go func() {
		_, err := pair.client.Call(context.Background(), "session/prompt", json.RawMessage(`{"text":"fixture"}`))
		errorResult <- err
	}()
	errorRequest, err := pair.server.Read()
	if err != nil {
		t.Fatal(err)
	}
	nativeErr := &cursoracp.RPCError{Code: -32000, Message: "native failure", Data: json.RawMessage(`{"secret":"not logged"}`)}
	if err := pair.server.Write(cursoracp.Message{JSONRPC: "2.0", ID: errorRequest.ID, Error: nativeErr}); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-errorResult:
		var got *cursoracp.RPCError
		if !errors.As(err, &got) || got.Code != nativeErr.Code || got.Message != nativeErr.Message {
			t.Fatalf("Call error=%v, want RPCError code/message", err)
		}
		if err.Error() == "" || containsSecret(err.Error()) {
			t.Fatalf("RPCError string is not redacted: %q", err.Error())
		}
	case <-time.After(2 * time.Second):
		t.Fatal("RPC error Call timed out")
	}
}

func containsSecret(s string) bool {
	return s == "native failure" || s == "not logged" || s == "secret"
}

func TestDuplexClientProcessesReverseRequestAndNotificationWhileCallWaits(t *testing.T) {
	requestSeen := make(chan cursoracp.Message, 1)
	notificationSeen := make(chan cursoracp.Message, 1)
	pair := makeClientPair(t, cursoracp.ClientOptions{
		OnRequest: func(_ context.Context, m cursoracp.Message) (json.RawMessage, *cursoracp.RPCError) {
			requestSeen <- m
			return json.RawMessage(`{"decision":"deny"}`), nil
		},
		OnNotification: func(_ context.Context, m cursoracp.Message) { notificationSeen <- m },
	})
	callDone := make(chan error, 1)
	go func() {
		_, err := pair.client.Call(context.Background(), "initialize", json.RawMessage(`{"protocolVersion":1}`))
		callDone <- err
	}()
	outgoing, err := pair.server.Read()
	if err != nil {
		t.Fatal(err)
	}
	if outgoing.Method != "initialize" {
		t.Fatalf("outgoing call = %+v", outgoing)
	}
	if err := pair.server.Write(cursoracp.Message{JSONRPC: "2.0", ID: json.RawMessage(`"reverse-1"`), Method: "session/request_permission", Params: json.RawMessage(`{"scope":"fixture"}`)}); err != nil {
		t.Fatal(err)
	}
	if err := pair.server.Write(cursoracp.Message{JSONRPC: "2.0", Method: "session/update", Params: json.RawMessage(`{"seq":1}`)}); err != nil {
		t.Fatal(err)
	}
	select {
	case request := <-requestSeen:
		if request.Method != "session/request_permission" || string(request.ID) != `"reverse-1"` {
			t.Fatalf("reverse request = %+v", request)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("reverse request callback timed out")
	}
	response, err := pair.server.Read()
	if err != nil {
		t.Fatal(err)
	}
	if response.Method != "" || string(response.ID) != `"reverse-1"` || string(response.Result) != `{"decision":"deny"}` {
		t.Fatalf("reverse response = %+v", response)
	}
	select {
	case notification := <-notificationSeen:
		if notification.Method != "session/update" || notification.ID != nil {
			t.Fatalf("notification = %+v", notification)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("notification callback timed out")
	}
	if err := pair.server.Write(cursoracp.Message{JSONRPC: "2.0", ID: outgoing.ID, Result: json.RawMessage(`null`)}); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-callDone:
		if err != nil {
			t.Fatalf("initialize Call: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("initialize Call did not complete after reverse traffic")
	}
}

func TestDuplexClientDoesNotDefaultApproveWithoutHandler(t *testing.T) {
	pair := makeClientPair(t, cursoracp.ClientOptions{})
	if err := pair.server.Write(cursoracp.Message{JSONRPC: "2.0", ID: json.RawMessage(`"permission-1"`), Method: "session/request_permission", Params: json.RawMessage(`{"scope":"fixture"}`)}); err != nil {
		t.Fatal(err)
	}
	response, err := pair.server.Read()
	if err != nil {
		t.Fatal(err)
	}
	if response.Error == nil || response.Error.Code != -32601 || string(response.ID) != `"permission-1"` {
		t.Fatalf("default reverse response = %+v, want -32601 with original id", response)
	}
}

func TestDuplexClientCancellationBeforeAndAfterWrite(t *testing.T) {
	pair := makeClientPair(t, cursoracp.ClientOptions{})
	before, cancelBefore := context.WithCancel(context.Background())
	cancelBefore()
	if _, err := pair.client.Call(before, "session/prompt", json.RawMessage(`{"text":"not sent"}`)); !errors.Is(err, context.Canceled) {
		t.Fatalf("before-write error = %v, want context.Canceled", err)
	}
	readRequest := make(chan cursoracp.Message, 1)
	go func() {
		message, _ := pair.server.Read()
		readRequest <- message
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Millisecond)
	defer cancel()
	callDone := make(chan error, 1)
	go func() {
		_, err := pair.client.Call(ctx, "session/prompt", json.RawMessage(`{"text":"effect unknown"}`))
		callDone <- err
	}()
	select {
	case request := <-readRequest:
		if request.Method != "session/prompt" {
			t.Fatalf("after-write request = %+v", request)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("after-write request was not sent")
	}
	select {
	case err := <-callDone:
		if !errors.Is(err, context.DeadlineExceeded) || !errors.Is(err, cursoracp.ErrOutcomeUnknown) {
			t.Fatalf("after-write error = %v, want DeadlineExceeded+ErrOutcomeUnknown", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("after-write cancellation timed out")
	}
}

func TestDuplexClientLateResponseCannotResolveNextCall(t *testing.T) {
	pair := makeClientPair(t, cursoracp.ClientOptions{})
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	firstDone := make(chan error, 1)
	go func() {
		_, err := pair.client.Call(ctx, "session/prompt", json.RawMessage(`{"text":"first"}`))
		firstDone <- err
	}()
	first, err := pair.server.Read()
	if err != nil {
		t.Fatal(err)
	}
	if err := <-firstDone; !errors.Is(err, context.DeadlineExceeded) || !errors.Is(err, cursoracp.ErrOutcomeUnknown) {
		t.Fatalf("first call error = %v", err)
	}

	secondDone := make(chan error, 1)
	go func() {
		_, err := pair.client.Call(context.Background(), "session/prompt", json.RawMessage(`{"text":"second"}`))
		secondDone <- err
	}()
	second, err := pair.server.Read()
	if err != nil {
		t.Fatal(err)
	}
	if err := pair.server.Write(cursoracp.Message{JSONRPC: "2.0", ID: first.ID, Result: json.RawMessage(`{"stale":true}`)}); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-secondDone:
		t.Fatalf("second call resolved from stale response: %v", err)
	case <-time.After(40 * time.Millisecond):
	}
	if err := pair.server.Write(cursoracp.Message{JSONRPC: "2.0", ID: second.ID, Result: json.RawMessage(`{"ok":true}`)}); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-secondDone:
		if err != nil {
			t.Fatalf("second call: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("second call did not resolve")
	}
}

func TestDuplexClientCloseUnblocksPendingCall(t *testing.T) {
	pair := makeClientPair(t, cursoracp.ClientOptions{})
	callDone := make(chan error, 1)
	go func() {
		_, err := pair.client.Call(context.Background(), "session/prompt", json.RawMessage(`{"text":"blocked"}`))
		callDone <- err
	}()
	if err := pair.client.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-callDone:
		if !errors.Is(err, cursoracp.ErrClosed) {
			t.Fatalf("pending Call error = %v, want ErrClosed", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Close did not unblock pending Call")
	}
	select {
	case <-pair.client.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("Done did not close")
	}
	if !errors.Is(pair.client.Err(), cursoracp.ErrClosed) {
		t.Fatalf("Err = %v, want ErrClosed", pair.client.Err())
	}
}
