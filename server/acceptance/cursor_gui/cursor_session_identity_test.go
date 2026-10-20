package cursor_gui_test

import (
	"context"
	"encoding/json"
	"net"
	"os"
	"testing"
	"time"

	"github.com/agentmirror/agentmirror/internal/cursoracp"
	"github.com/agentmirror/agentmirror/internal/cursorprovider"
)

const (
	cl01CorralSession = "11111111-1111-4111-8111-111111111111"
	cl01Workspace     = "/private/fixture/workspace"
	cl01NativeID      = "native-session-opaque-1"
)

type cl01Scenario struct {
	newSession bool
	loadResult json.RawMessage
	loadError  *cursoracp.RPCError
	wrongRPCID bool
	preReplay  bool
}

type cl01StartResult struct {
	adapter *cursorprovider.Adapter
	err     error
}

// runCL01Start drives the public provider seam over a real in-memory duplex
// stream. It deliberately answers only the documented ACP methods; no
// provider internals or private fixture runner are used.
func runCL01Start(t *testing.T, scenario cl01Scenario) (cl01StartResult, []string) {
	t.Helper()
	clientConn, serverConn := net.Pipe()
	server, err := cursoracp.NewCodec(serverConn, serverConn, 0)
	if err != nil {
		t.Fatal(err)
	}
	storeDir := t.TempDir()
	if err := os.Chmod(storeDir, 0o700); err != nil {
		t.Fatal(err)
	}
	store, err := cursorprovider.OpenStore(storeDir)
	if err != nil {
		t.Fatal(err)
	}

	methods := make(chan string, 32)
	serverDone := make(chan struct{})
	go func() {
		defer close(serverDone)
		defer serverConn.Close()
		for {
			message, readErr := server.Read()
			if readErr != nil {
				return
			}
			if message.Method == "" {
				continue
			}
			methods <- message.Method
			switch message.Method {
			case "initialize":
				_ = server.Write(cursoracp.Message{
					JSONRPC: "2.0",
					ID:      message.ID,
					Result:  json.RawMessage(`{"protocolVersion":1,"agentCapabilities":{"loadSession":true},"authMethods":[{"id":"cursor_login"}]}`),
				})
			case "authenticate":
				_ = server.Write(cursoracp.Message{JSONRPC: "2.0", ID: message.ID, Result: json.RawMessage(`{}`)})
			case "session/load", "session/new":
				if scenario.preReplay && message.Method == "session/load" {
					// The target replay precedes the response. The background ID
					// must not become part of the authorized target session.
					_ = server.Write(cursoracp.Message{JSONRPC: "2.0", Method: "session/update", Params: json.RawMessage(`{"sessionId":"native-session-opaque-1","update":{"sessionUpdate":"session_info_update","title":"target"}}`)})
					_ = server.Write(cursoracp.Message{JSONRPC: "2.0", Method: "session/update", Params: json.RawMessage(`{"sessionId":"other-authorized-session","update":{"sessionUpdate":"session_info_update","title":"background"}}`)})
				}
				if message.Method == "session/load" {
					if scenario.loadError != nil {
						_ = server.Write(cursoracp.Message{JSONRPC: "2.0", ID: message.ID, Error: scenario.loadError})
						continue
					}
					responseID := message.ID
					if scenario.wrongRPCID {
						responseID = json.RawMessage(`999999`)
					}
					response := cursoracp.Message{JSONRPC: "2.0", ID: responseID, Result: scenario.loadResult}
					_ = server.Write(response)
					continue
				}
				_ = server.Write(cursoracp.Message{JSONRPC: "2.0", ID: message.ID, Result: scenario.loadResult})
			}
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	result := make(chan cl01StartResult, 1)
	go func() {
		nativeID := cl01NativeID
		if scenario.newSession {
			nativeID = ""
		}
		options := cursorprovider.Options{
			SessionID:       cl01CorralSession,
			Workspace:       cl01Workspace,
			NativeSessionID: nativeID,
			NewSession:      scenario.newSession,
			Store:           store,
			Disclosure:      func(string, json.RawMessage) bool { return true },
		}
		adapter, startErr := cursorprovider.Start(ctx, clientConn, options)
		result <- cl01StartResult{adapter: adapter, err: startErr}
	}()

	var outcome cl01StartResult
	select {
	case outcome = <-result:
	case <-ctx.Done():
		outcome.err = ctx.Err()
	}
	if outcome.adapter != nil {
		_ = outcome.adapter.Close()
	}
	_ = store.Close()
	_ = clientConn.Close()
	<-serverDone

	var gotMethods []string
	for {
		select {
		case method := <-methods:
			gotMethods = append(gotMethods, method)
		default:
			return outcome, gotMethods
		}
	}
}

func TestCL01SessionLoadUsesAuthorizedIdentityWhenResponseOmitsEcho(t *testing.T) {
	for name, result := range map[string]json.RawMessage{
		"empty object":  json.RawMessage(`{}`),
		"config only":   json.RawMessage(`{"configOptions":[],"modes":[]}`),
		"matching echo": json.RawMessage(`{"sessionId":"native-session-opaque-1"}`),
	} {
		t.Run(name, func(t *testing.T) {
			outcome, methods := runCL01Start(t, cl01Scenario{loadResult: result})
			if outcome.err != nil {
				t.Fatalf("load %s rejected: %v; methods=%v", name, outcome.err, methods)
			}
			if !containsMethod(methods, "session/load") || containsMethod(methods, "session/new") {
				t.Fatalf("methods=%v, expected load only", methods)
			}
		})
	}
}

func TestCL01SessionLoadRejectsInvalidIdentityAndNeverCreatesFallback(t *testing.T) {
	for name, result := range map[string]json.RawMessage{
		"different echo": json.RawMessage(`{"sessionId":"other-session"}`),
		"null echo":      json.RawMessage(`{"sessionId":null}`),
		"empty echo":     json.RawMessage(`{"sessionId":""}`),
		"wrong type":     json.RawMessage(`{"sessionId":42}`),
		"null result":    json.RawMessage(`null`),
		"array result":   json.RawMessage(`[]`),
	} {
		t.Run(name, func(t *testing.T) {
			outcome, methods := runCL01Start(t, cl01Scenario{loadResult: result})
			if outcome.err == nil {
				t.Fatalf("load %s unexpectedly reached Ready; methods=%v", name, methods)
			}
			if containsMethod(methods, "session/new") {
				t.Fatalf("load failure auto-created a session: methods=%v", methods)
			}
		})
	}

	t.Run("missing result", func(t *testing.T) {
		// A nil RawMessage leaves the result member absent on the JSON-RPC
		// envelope; it is not equivalent to an omitted sessionId field.
		outcome, methods := runCL01Start(t, cl01Scenario{loadResult: nil})
		if outcome.err == nil || containsMethod(methods, "session/new") {
			t.Fatalf("missing result outcome=%v methods=%v", outcome.err, methods)
		}
	})

	t.Run("rpc error", func(t *testing.T) {
		outcome, methods := runCL01Start(t, cl01Scenario{
			loadError: &cursoracp.RPCError{Code: -32000, Message: "load rejected"},
		})
		if outcome.err == nil || containsMethod(methods, "session/new") {
			t.Fatalf("RPC error outcome=%v methods=%v", outcome.err, methods)
		}
	})

	t.Run("wrong rpc id", func(t *testing.T) {
		outcome, methods := runCL01Start(t, cl01Scenario{
			loadResult: json.RawMessage(`{}`),
			wrongRPCID: true,
		})
		if outcome.err == nil || containsMethod(methods, "session/new") {
			t.Fatalf("wrong RPC id outcome=%v methods=%v", outcome.err, methods)
		}
	})
}

func TestCL01SessionNewRequiresReturnedNativeID(t *testing.T) {
	for name, result := range map[string]json.RawMessage{
		"valid id":     json.RawMessage(`{"sessionId":"new-native-session"}`),
		"empty object": json.RawMessage(`{}`),
		"null":         json.RawMessage(`null`),
		"empty id":     json.RawMessage(`{"sessionId":""}`),
		"null id":      json.RawMessage(`{"sessionId":null}`),
		"wrong type":   json.RawMessage(`{"sessionId":true}`),
	} {
		t.Run(name, func(t *testing.T) {
			outcome, methods := runCL01Start(t, cl01Scenario{newSession: true, loadResult: result})
			valid := name == "valid id"
			if valid && outcome.err != nil {
				t.Fatalf("new session rejected: %v methods=%v", outcome.err, methods)
			}
			if !valid && outcome.err == nil {
				t.Fatalf("invalid new response reached Ready: methods=%v", methods)
			}
			if !containsMethod(methods, "session/new") || containsMethod(methods, "session/load") {
				t.Fatalf("methods=%v, expected new only", methods)
			}
		})
	}
}

func TestCL01LoadReplayBeforeResponseIsNotAReadyOrIdentityShortcut(t *testing.T) {
	outcome, methods := runCL01Start(t, cl01Scenario{loadResult: json.RawMessage(`{}`), preReplay: true})
	if outcome.err != nil {
		t.Fatalf("valid load with pre-response replay rejected: %v methods=%v", outcome.err, methods)
	}
	if !containsMethod(methods, "session/load") || containsMethod(methods, "session/new") {
		t.Fatalf("methods=%v, expected authorized load only", methods)
	}
}

func containsMethod(methods []string, want string) bool {
	for _, method := range methods {
		if method == want {
			return true
		}
	}
	return false
}
