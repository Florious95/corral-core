package api

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/agentmirror/agentmirror/internal/bridge"
	"github.com/agentmirror/agentmirror/internal/discovery"
	"github.com/agentmirror/agentmirror/internal/guirpc"
	"github.com/agentmirror/agentmirror/internal/protocol"
)

// Real offline Pi and the delivered windowed WS path; no model/provider calls.
func TestWindowedNativePiSessionActions(t *testing.T) {
	root := os.Getenv("NATIVE_ACTIONS_ROOT")
	if root == "" {
		t.Skip("set NATIVE_ACTIONS_ROOT to a private short directory")
	}
	sock := filepath.Join(root, "actions.sock")
	if !filepath.IsAbs(root) || len(sock) >= 100 {
		t.Fatal("invalid isolated socket")
	}
	dir := filepath.Join(root, "sessions")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	active := filepath.Join(dir, "active.jsonl")
	const sid = "11111111-2222-4333-8444-555555555555"
	head, _ := json.Marshal(map[string]any{"type": "session", "version": 3, "id": sid, "cwd": root, "timestamp": "2026-10-06T00:00:00Z"})
	data := append(head, '\n')
	data = append(data, []byte(`{"type":"message","id":"user-one","parentId":null,"timestamp":"2026-10-06T00:00:01Z","message":{"role":"user","content":[{"type":"text","text":"retained native question"}],"timestamp":1}}`+"\n")...)
	if err := os.WriteFile(active, data, 0600); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("tmux", append([]string{"-f", "/dev/null", "-S", sock}, args...)...)
		cmd.Env = append(os.Environ(), "TMUX=")
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("owned tmux %s: %v", args[0], err)
		}
		return strings.TrimSpace(string(out))
	}
	pi, err := exec.LookPath("pi")
	if err != nil {
		t.Fatal(err)
	}
	run("new-session", "-d", "-s", "native-actions", "-c", root, "-e", "PI_CODING_AGENT_DIR="+filepath.Join(root, "agent"), pi, "--mode", "rpc", "--offline", "--no-extensions", "--no-skills", "--no-context-files", "--no-mcp", "--session", active, "--session-dir", dir)
	t.Cleanup(func() { exec.Command("tmux", "-S", sock, "kill-server").Run() })
	if run("list-sessions", "-F", "#{session_name}") != "native-actions" {
		t.Fatal("socket ownership failed")
	}
	pane := discovery.Pane{Socket: sock, PaneID: run("list-panes", "-F", "#{pane_id}"), CWD: root, Command: "pi", Width: 80, Height: 24}
	model := &discovery.Model{Workspaces: []discovery.Workspace{{CWD: root, Panes: []discovery.Pane{pane}}}}
	env := startWS(t, Options{Token: "test-token", Discoverer: scriptedDiscoverer{model: model}, ListInterval: time.Hour})
	ack := sendRawControl(t, env, `{"v":1,"type":"auth","payload":{"token":"test-token","capabilities":["conversation_v1","conversation_window_v1"]}}`)
	if !strings.Contains(string(ack.Payload), "conversation_window_v1") {
		t.Fatal("window capability not negotiated")
	}
	env.sendFrame(&protocol.List{ReqID: 1})
	listing := readUntil[protocol.Listing](t, env)
	if len(listing.Workspaces) != 1 || len(listing.Workspaces[0].Sessions) != 1 || !listing.Workspaces[0].Sessions[0].Conversation {
		t.Fatal("real Pi not advertised")
	}
	ref := sessionRef(pane)
	env.sendFrame(&protocol.ConversationSubscribe{Ref: ref, HistoryMode: "windowed"})
	ready := readUntil[protocol.ConversationReady](t, env)
	if ready.HistoryMode != "windowed" || ready.SessionID != sid {
		t.Fatalf("wrong real window: %+v", ready)
	}
	native := bridge.NewPane(sock, pane.PaneID)
	before, err := native.NativePi(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	action := func(kind string, fields map[string]any) map[string]any {
		t.Helper()
		fields["type"] = kind
		raw, _ := json.Marshal(fields)
		env.sendFrame(&protocol.ConversationCommand{Ref: ref, ID: kind, Command: raw})
		for {
			event := readUntil[protocol.ConversationEvent](t, env)
			var response struct {
				ID      string         `json:"id"`
				Success bool           `json:"success"`
				Error   string         `json:"error"`
				Data    map[string]any `json:"data"`
			}
			if json.Unmarshal(event.Event, &response) != nil || response.ID != kind {
				continue
			}
			if !response.Success {
				t.Fatalf("real window %s failed: %s", kind, response.Error)
			}
			return response.Data
		}
	}
	reattach := func(wantID string) {
		t.Helper()
		env.sendFrame(&protocol.ConversationSubscribe{Ref: ref, HistoryMode: "windowed"})
		next := readUntil[protocol.ConversationReady](t, env)
		if next.SessionID != wantID || next.ViewID == ready.ViewID {
			t.Fatalf("view/session replacement failed: %+v", next)
		}
		ready = next
	}
	listed, _ := json.Marshal(action("list_sessions", map[string]any{}))
	if !strings.Contains(string(listed), sid) {
		t.Fatal("native catalog omitted current session")
	}
	reattach(sid)
	points := action("fork_points", map[string]any{})["points"].([]any)
	if len(points) != 1 || points[0].(map[string]any)["text"] != "retained native question" {
		t.Fatal("wrong native fork points")
	}
	reattach(sid)
	rename := action("rename_session", map[string]any{"name": "Confirmed native title"})
	if rename["sessionName"] != "Confirmed native title" || rename["session_id"] != sid {
		t.Fatal("native rename not confirmed")
	}
	reattach(sid)
	// Export uses the real authenticated HTTP route and official Pi HTML exporter.
	// A read-only export (including a stale-ID rejection) must not retire the GUI source.
	for _, tc := range []struct {
		name, id, reference, bearer string
		status                      int
	}{
		{"official HTML", sid, ref, "test-token", http.StatusOK},
		{"wrong token", sid, ref, "incorrect", http.StatusUnauthorized},
		{"wrong ref", sid, "unknown", "test-token", http.StatusNotFound},
		{"stale SID", "expired-session", ref, "test-token", http.StatusConflict},
	} {
		request, _ := http.NewRequest(http.MethodGet, env.hsrv.URL+"/artifacts/"+url.PathEscape(tc.id)+"/export?ref="+url.QueryEscape(tc.reference), nil)
		request.Header.Set("Authorization", "Bearer "+tc.bearer)
		request.Header.Set("Accept", "text/html")
		response, err := (&http.Client{Timeout: 45 * time.Second}).Do(request)
		if err != nil {
			t.Fatal(err)
		}
		html, err := io.ReadAll(io.LimitReader(response.Body, guirpc.MaxArtifactBytes+1))
		response.Body.Close()
		if err != nil || response.StatusCode != tc.status {
			t.Fatalf("%s: status=%d err=%v", tc.name, response.StatusCode, err)
		}
		if tc.status == http.StatusOK {
			if !strings.HasPrefix(response.Header.Get("Content-Type"), "text/html") || !strings.Contains(strings.ToLower(string(html)), "<!doctype html>") || int64(len(html)) > guirpc.MaxArtifactBytes || response.ContentLength != int64(len(html)) {
				t.Fatal("official HTML was not completely streamed")
			}
			if err := os.WriteFile(filepath.Join(root, "downloaded-session.html"), html, 0600); err != nil {
				t.Fatal(err)
			}
		}
		unchanged, _ := windowHistoryRequest(t, env, ready, ref, "initial")
		if unchanged.StatusCode != http.StatusOK {
			t.Fatalf("%s retired the existing window: history status=%d", tc.name, unchanged.StatusCode)
		}
	}
	// The original observer must still route commands; no re-subscribe or source replacement is allowed.
	env.sendFrame(&protocol.ConversationCommand{Ref: ref, ID: "after-export", Command: json.RawMessage(`{"type":"get_state"}`)})
exportReceipt:
	for {
		frame := readControlWithTimeout(t, env, 5*time.Second)
		switch value := frame.(type) {
		case protocol.ConversationResync, protocol.ConversationClosed:
			t.Fatalf("read-only export closed/resynced the native view: %T", frame)
		case protocol.ConversationEvent:
			var response struct {
				ID      string `json:"id"`
				Success bool   `json:"success"`
			}
			if json.Unmarshal(value.Event, &response) == nil && response.ID == "after-export" {
				if !response.Success || value.ViewID != ready.ViewID || value.SourceEpoch != ready.SourceEpoch {
					t.Fatal("original window did not remain command-capable after export")
				}
				break exportReceipt
			}
		}
	}
	cloneID, _ := action("clone_session", map[string]any{})["session_id"].(string)
	if cloneID == "" || cloneID == sid {
		t.Fatal("clone did not allocate native session")
	}
	reattach(cloneID)
	response, history := windowHistoryRequest(t, env, ready, ref, "initial")
	if response.StatusCode != 200 || !strings.Contains(string(history), "retained native question") {
		t.Fatal("clone lost actual native context")
	}
	resumed := action("resume_session", map[string]any{"sessionId": sid})
	if resumed["session_id"] != sid {
		t.Fatal("history selection not committed")
	}
	reattach(sid)
	points = action("fork_points", map[string]any{})["points"].([]any)
	reattach(sid)
	fork := action("fork_session", map[string]any{"pointId": points[0].(map[string]any)["id"]})
	forkID, _ := fork["session_id"].(string)
	if forkID == "" || forkID == sid || fork["draft"] != "retained native question" {
		t.Fatal("fork session/draft not committed")
	}
	reattach(forkID)
	created := action("new_session", map[string]any{})
	newID, _ := created["session_id"].(string)
	if newID == "" || newID == forkID || created["sessionName"] != "" {
		t.Fatal("new session not reset")
	}
	reattach(newID)
	response, history = windowHistoryRequest(t, env, ready, ref, "initial")
	if response.StatusCode != 200 || strings.Contains(string(history), "retained native question") {
		t.Fatal("new session retained old context")
	}
	after, err := native.NativePi(context.Background())
	if err != nil || after.PID != before.PID || after.Started != before.Started {
		t.Fatal("native owner changed")
	}
}
