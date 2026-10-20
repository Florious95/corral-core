package cursorprovider

import (
	"encoding/json"
	"testing"

	"github.com/agentmirror/agentmirror/internal/cursoracp"
)

func TestCL01LoadOmissionAndStrictExplicitEcho(t *testing.T) {
	for _, input := range []string{`{}`, `{"modes":{"currentModeId":"agent"}}`, `{"sessionId":"authorized-native"}`} {
		id, err := resolveNativeSessionResult(false, "authorized-native", json.RawMessage(input))
		if err != nil || id != "authorized-native" {
			t.Fatalf("valid load response rejected: %s", input)
		}
	}
	for _, input := range []string{`null`, `[]`, `false`, `"text"`, `{"sessionId":null}`, `{"sessionId":""}`, `{"sessionId":0}`, `{"sessionId":{}}`, `{"sessionId":"other-native"}`} {
		if _, err := resolveNativeSessionResult(false, "authorized-native", json.RawMessage(input)); err == nil {
			t.Fatalf("invalid load response accepted: %s", input)
		}
	}
	for _, input := range []string{`{}`, `null`, `{"sessionId":null}`, `{"sessionId":""}`} {
		if _, err := resolveNativeSessionResult(true, "", json.RawMessage(input)); err == nil {
			t.Fatal("new silently adopted a missing identity")
		}
	}
}
func TestCL01ProvisionalLoadUpdatesAreBoundOrQuarantined(t *testing.T) {
	f := &nativeFixture{loadResult: json.RawMessage(`{"modes":{"currentModeId":"agent"}}`), beforeLoad: func(codec *cursoracp.Codec) {
		_ = update(codec, map[string]any{"sessionUpdate": "agent_message_chunk", "content": map[string]string{"type": "text", "text": "authorized replay"}})
		params, _ := json.Marshal(map[string]any{"sessionId": "external-unbound-session", "update": map[string]any{"sessionUpdate": "agent_message_chunk", "content": map[string]string{"type": "text", "text": "must not disclose"}}})
		_ = codec.Write(cursoracp.Message{Method: "session/update", Params: params})
	}}
	a, err := startFixture(t, f, func(o *Options) { o.NewSession = false; o.NativeSessionID = "native-session" })
	if err != nil {
		t.Fatal(err)
	}
	if a.State().State != "Ready" || a.nativeSession != "native-session" || a.QuarantinedNotifications() != 1 {
		t.Fatal("load context was guessed or foreign replay was not isolated")
	}
	found := false
	for len(a.events) > 0 {
		event := <-a.Events()
		if event.Text == "must not disclose" {
			t.Fatal("foreign replay polluted the target session")
		}
		if event.Text == "authorized replay" {
			found = true
		}
	}
	if !found {
		t.Fatal("authorized provisional replay was discarded")
	}
}
