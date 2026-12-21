package guirpc

// Developer-owned native-response probe. No process/model/credentials are involved.
// @contract only explicit success plus cancelled:false may retire the old history.

import (
	"encoding/json"
	"io"
	"testing"
)

func TestIssue89NewSessionRequiresNativeChangeEvidence(t *testing.T) {
	cases := []struct {
		name    string
		raw     string
		changed bool
	}{
		{"confirmed", `{"type":"response","id":"fixture-new","command":"new_session","success":true,"data":{"cancelled":false}}`, true},
		{"cancelled", `{"type":"response","id":"fixture-new","command":"new_session","success":true,"data":{"cancelled":true}}`, false},
		{"missing_data", `{"type":"response","id":"fixture-new","command":"new_session","success":true}`, false},
		{"null_data", `{"type":"response","id":"fixture-new","command":"new_session","success":true,"data":null}`, false},
		{"missing_cancelled", `{"type":"response","id":"fixture-new","command":"new_session","success":true,"data":{}}`, false},
		{"null_cancelled", `{"type":"response","id":"fixture-new","command":"new_session","success":true,"data":{"cancelled":null}}`, false},
		{"failed", `{"type":"response","id":"fixture-new","command":"new_session","success":false,"error":"fixture denied"}`, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorker(io.Discard)
			t.Cleanup(w.shutdown)
			w.ingest([]byte(`{"type":"message_start","message":{"role":"user","content":"old fixture"}}`))
			_, _, live := w.attach(Hello{Type: "hello", Stream: w.stream, AfterSeq: w.seq}, true)
			t.Cleanup(func() { w.detach(live) })
			w.ingest([]byte(tc.raw))
			var got []string
			for len(live.ch) > 0 {
				var record struct {
					Event struct {
						Type string `json:"type"`
						ID   string `json:"id"`
					} `json:"event"`
				}
				if err := json.Unmarshal(<-live.ch, &record); err != nil {
					t.Fatal(err)
				}
				got = append(got, record.Event.Type)
				if record.Event.Type == "response" && record.Event.ID != "fixture-new" {
					t.Fatal("native correlation lost")
				}
			}
			if len(got) == 0 || got[0] != "response" {
				t.Fatalf("native response not forwarded: %v", got)
			}
			reset := len(got) == 2 && got[1] == "session_reset"
			if reset != tc.changed {
				t.Fatalf("reset=%v, native change proven=%v; events=%v", reset, tc.changed, got)
			}
			_, history, historyClient := w.attach(Hello{}, true)
			w.detach(historyClient)
			if len(history) != 1 {
				t.Fatalf("unexpected retained history length: %d", len(history))
			}
			var retained struct {
				Event struct {
					Type string `json:"type"`
				} `json:"event"`
			}
			if err := json.Unmarshal(history[0], &retained); err != nil {
				t.Fatal(err)
			}
			want := "message_start"
			if tc.changed {
				want = "session_reset"
			}
			if retained.Event.Type != want {
				t.Fatalf("retained=%s want=%s", retained.Event.Type, want)
			}
		})
	}
}

func TestIssue89ConfirmedNewSessionResetsLiveState(t *testing.T) {
	for _, tc := range []struct {
		name    string
		data    string
		changed bool
	}{
		{"confirmed", `,"data":{"cancelled":false}`, true},
		{"cancelled", `,"data":{"cancelled":true}`, false},
		{"unknown", ``, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorker(io.Discard)
			t.Cleanup(w.shutdown)
			var activity []bool
			w.onRunning = func(running bool) { activity = append(activity, running) }
			w.ingest([]byte(`{"type":"agent_start"}`))
			w.ingest([]byte(`{"type":"compaction_start"}`))
			w.ingest([]byte(`{"type":"queue_update","steering":[{}],"followUp":[{}]}`))
			w.ingest([]byte(`{"type":"tool_execution_update","toolCallId":"fixture-tool","partialResult":{"content":[]}}`))
			if !w.busy() {
				t.Fatal("fixture never became busy")
			}
			w.ingest([]byte(`{"type":"response","id":"fixture-new","command":"new_session","success":true` + tc.data + `}`))
			ready, _, _ := w.attach(Hello{}, false)
			if w.busy() != !tc.changed || ready.Running != !tc.changed {
				t.Fatalf("native_changed=%v busy=%v ready_running=%v", tc.changed, w.busy(), ready.Running)
			}
			if activity[len(activity)-1] != !tc.changed {
				t.Fatalf("activity was not updated: %v", activity)
			}
			if tc.changed && len(w.lastTool) != 0 {
				t.Fatalf("old tool rate-limit state retained: %d", len(w.lastTool))
			}
		})
	}
}
