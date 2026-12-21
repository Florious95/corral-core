package api

// Opt-in actual installed Pi -> real verified Manager -> negotiated WS + HTTP boundary.
// This creates its own private tmux socket/native session and NEVER uses a fake WindowTransport.
// It is fixture-data/native transport evidence, not weak-network/device/performance acceptance.
import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/agentmirror/agentmirror/internal/bridge"
	"github.com/agentmirror/agentmirror/internal/discovery"
	"github.com/agentmirror/agentmirror/internal/guirpc"
	"github.com/agentmirror/agentmirror/internal/protocol"
	"github.com/coder/websocket"
)

func TestConversationWindowNativeRealManager(t *testing.T) {
	root := os.Getenv("ISSUE85_NATIVE_MANAGER_ROOT")
	if root == "" {
		t.Skip("explicit project-owned private native fixture only")
	}
	root, err := filepath.Abs(root)
	if err != nil || !strings.Contains(root, "/.team/nodes/issue85-dev/") {
		t.Fatal("unsafe native root")
	}
	dir, err := os.MkdirTemp(root, "mgr-")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"agent", "tmp"} {
		if err = os.Mkdir(filepath.Join(dir, name), 0700); err != nil {
			t.Fatal(err)
		}
	}
	sock := filepath.Join(dir, "m")
	if len(sock) >= 100 {
		t.Fatal("private socket path too long")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 80*time.Second)
	defer cancel()
	run := func(args ...string) string {
		t.Helper()
		cmd := exec.CommandContext(ctx, "tmux", append([]string{"-S", sock}, args...)...)
		cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + dir, "LANG=en_US.UTF-8", "TMUX=", "DO_NOT_TRACK=1", "PI_CODING_AGENT_DIR=" + filepath.Join(dir, "agent"), "TMPDIR=" + filepath.Join(dir, "tmp")}
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("owned tmux %s failed: %v", args[0], err)
		}
		return strings.TrimSpace(string(out))
	}
	id := "85111111-2222-4333-8444-555555555555"
	file := filepath.Join(dir, "session.jsonl")
	var seed bytes.Buffer
	encode := json.NewEncoder(&seed)
	if err = encode.Encode(map[string]any{"type": "session", "version": 3, "id": id, "timestamp": "2026-10-12T00:00:00.000Z", "cwd": dir}); err != nil {
		t.Fatal(err)
	}
	parent := ""
	for n := 0; n < 1200; n++ {
		entry := fmt.Sprintf("%08x", n+1)
		text := fmt.Sprintf("NATIVE_%04d_", n) + strings.Repeat("x", 4096)
		if n == 1199 {
			text = fmt.Sprintf("NATIVE_%04d_", n) + strings.Repeat("界", 24000)
		}
		if err = encode.Encode(map[string]any{"type": "message", "id": entry, "parentId": parent, "timestamp": "2026-10-12T00:00:01.000Z", "message": map[string]any{"role": "user", "content": []any{map[string]string{"type": "text", "text": text}}, "timestamp": n + 1}}); err != nil {
			t.Fatal(err)
		}
		parent = entry
	}
	if err = os.WriteFile(file, seed.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	extension := filepath.Join(dir, "stimulus.ts")
	if err = os.WriteFile(extension, []byte(`export default function(pi) { pi.registerCommand("issue85-window-live", {handler:async(args)=>{ pi.sendMessage({customType:"issue85-window-fixture",content:args,display:true},{triggerTurn:false}); }}); }`), 0600); err != nil {
		t.Fatal(err)
	}
	pi, err := exec.LookPath("pi")
	if err != nil {
		t.Fatal(err)
	}
	run("new-session", "-d", "-s", "issue85-owned", "-c", dir, pi, "--mode", "rpc", "--session", file, "--offline", "--no-extensions", "-e", extension, "--no-skills", "--no-context-files", "--no-prompt-templates")
	run("set-option", "-w", "-t", "issue85-owned", "remain-on-exit", "on")
	t.Logf("owned private fixture=%s", dir)
	t.Cleanup(func() {
		if out, err := exec.Command("tmux", "-S", sock, "capture-pane", "-p", "-S", "-200", "-t", "issue85-owned").Output(); err == nil {
			_ = os.WriteFile(filepath.Join(dir, "private-pane.txt"), out, 0600)
		}
		_ = exec.Command("tmux", "-S", sock, "kill-server").Run()
	})
	if run("list-sessions", "-F", "#{session_name}") != "issue85-owned" {
		t.Fatal("private socket self-check failed")
	}
	pane := discovery.Pane{Socket: sock, PaneID: run("list-panes", "-F", "#{pane_id}"), CWD: dir, Command: "pi", Width: 80, Height: 24}
	native := bridge.NewPane(sock, pane.PaneID)
	var process bridge.NativeProcess
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); {
		process, err = native.NativeAgent(ctx)
		if err == nil {
			break
		}
		select {
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-time.After(50 * time.Millisecond):
		}
	}
	if err != nil || process.Provider != "pi" || process.Mode != "rpc" || process.Session != file {
		t.Fatal("native fixture setup identity unavailable")
	}
	manager := guirpc.NewManager()
	e := startWS(t, Options{Token: "test-token", ConversationBridge: manager, DisableNotifications: true, ListenPort: 1,
		Discoverer: scriptedDiscoverer{model: &discovery.Model{Workspaces: []discovery.Workspace{{CWD: dir, Panes: []discovery.Pane{pane}}}}}, ListInterval: time.Hour})
	ref := sessionRef(pane)
	ack := sendRawControl(t, e, `{"v":1,"type":"auth","payload":{"token":"test-token","capabilities":["conversation_v1","conversation_window_v1","conversation_live_range_v1"]}}`)
	if !strings.Contains(string(ack.Payload), `"conversation_window_v1"`) {
		t.Fatal("actual Manager did not negotiate windowed")
	}
	frames := make(chan protocol.Typed, 32)
	readErr := make(chan error, 1)
	var maxWS atomic.Int64
	readCtx, stopRead := context.WithCancel(ctx)
	defer stopRead()
	go func() {
		for {
			kind, raw, err := e.conn.Read(readCtx)
			if err != nil {
				readErr <- err
				return
			}
			if kind != websocket.MessageText {
				readErr <- fmt.Errorf("unexpected binary frame")
				return
			}
			if len(raw) > int(maxWS.Load()) {
				maxWS.Store(int64(len(raw)))
			}
			f, err := protocol.UnmarshalFrame(raw)
			if err != nil {
				readErr <- err
				return
			}
			if strings.HasPrefix(string(f.FrameType()), "conversation_") && len(raw) > protocol.ConversationLiveBytes {
				readErr <- fmt.Errorf("WS conversation envelope bytes=%d cap=%d", len(raw), protocol.ConversationLiveBytes)
				return
			}
			select {
			case frames <- f:
			case <-readCtx.Done():
				readErr <- readCtx.Err()
				return
			}
		}
	}()
	next := func() protocol.Typed {
		t.Helper()
		select {
		case f := <-frames:
			return f
		case err := <-readErr:
			t.Fatalf("real native WS read: %v", err)
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
		return nil
	}
	// AuthAck is not a discovery completion barrier. Wait for this real owned pane's catalog first.
	e.sendFrame(&protocol.List{ReqID: 85})
	for {
		if listing, ok := next().(protocol.Listing); ok && listing.ReqID == 85 {
			break
		}
	}
	entry := e.srv.catalogEntry(ref)
	if entry == nil || !entry.observation.Conversation {
		t.Fatal("owned native pane was not discovered as a conversation")
	}
	e.sendFrame(&protocol.ConversationSubscribe{Ref: ref, HistoryMode: "windowed"})
	var ready protocol.ConversationReady
	for ready.ViewID == "" {
		f := next()
		switch v := f.(type) {
		case protocol.ConversationReady:
			ready = v
		case protocol.ConversationEvent:
			t.Fatal("legacy replay leaked before window ready")
		case protocol.ConversationClosed:
			t.Fatalf("actual Manager closed during open: %s", v.Reason)
		}
	}
	if ready.Validate() != nil || ready.SessionID != id || ready.HistorySupport != "complete" || !ready.LiveRange {
		t.Fatalf("invalid real ready %+v", ready)
	}
	fetch := func(op, cursor, bodyRef string) protocol.ConversationHistoryPage {
		t.Helper()
		request := protocol.ConversationHistoryRequest{Ref: ref, ViewID: ready.ViewID, RequestID: "owned-http", Op: op, Cursor: cursor, BodyRef: bodyRef}
		raw, _ := json.Marshal(request)
		req, _ := http.NewRequestWithContext(ctx, http.MethodPost, e.hsrv.URL+"/conversation/history", bytes.NewReader(raw))
		req.Header.Set("Authorization", "Bearer test-token")
		response, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(io.LimitReader(response.Body, 129<<10))
		response.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
		cap := protocol.ConversationPageBytes
		if op == "initial" {
			cap = protocol.ConversationInitialBytes
		}
		if op == "body" {
			cap = protocol.ConversationBodyBytes
		}
		if response.StatusCode != 200 || len(data) > cap {
			t.Fatalf("real HTTP op=%s status=%d bytes=%d cap=%d", op, response.StatusCode, len(data), cap)
		}
		var page protocol.ConversationHistoryPage
		if json.Unmarshal(data, &page) != nil || page.SourceEpoch != ready.SourceEpoch || page.SnapshotSeq != *ready.SnapshotSeq {
			t.Fatal("HTTP source/H mismatch")
		}
		t.Logf("op=%s items=%d encoded_bytes=%d H=%d", op, len(page.Items), len(data), page.SnapshotSeq)
		return page
	}
	initial := fetch("initial", ready.WindowToken, "")
	if len(initial.Items) != 40 || !strings.HasPrefix(initial.Items[39].Summary, "NATIVE_1199_") || !initial.HasMoreBefore {
		t.Fatal("real native latest40 missing")
	}
	before := fetch("before", initial.BeforeCursor, "")
	if len(before.Items) > 80 || len(before.Items) == 0 || before.Items[len(before.Items)-1].OrderKey >= initial.Items[0].OrderKey {
		t.Fatal("real native older page seam")
	}
	after := fetch("after", before.AfterCursor, "")
	if len(after.Items) != 40 || after.Items[0].ID != initial.Items[0].ID {
		t.Fatal("real reverse cursor did not restore same window")
	}
	bodyRef := initial.Items[39].BodyRef
	cursor := ready.WindowToken
	full := ""
	chunks := 0
	for {
		page := fetch("body", cursor, bodyRef)
		full += page.Body
		chunks++
		if page.BodyComplete {
			break
		}
		if page.BodyCursor == "" || chunks > 10 {
			t.Fatal("body cursor did not converge")
		}
		cursor = page.BodyCursor
	}
	if chunks < 3 || full != "NATIVE_1199_"+strings.Repeat("界", 24000) {
		t.Fatal("real UTF8 deferred body lost content", chunks, len(full))
	}
	for n := 0; n < 3; n++ {
		pingCtx, stop := context.WithTimeout(ctx, 2*time.Second)
		err = e.conn.Ping(pingCtx)
		stop()
		if err != nil {
			t.Fatal("real Manager window blocked Pong", err)
		}
	}
	e.sendFrame(&protocol.ConversationCommand{Ref: ref, ID: "c1", Command: json.RawMessage(`{"type":"prompt","message":"/issue85-window-live REAL_NATIVE_LIVE"}`)})
	responseSeen, liveSeen := false, false
	liveSeq := *ready.SnapshotSeq
	for !responseSeen || !liveSeen {
		f := next()
		switch v := f.(type) {
		case protocol.ConversationEvent:
			var result struct {
				Type, ID string
				Success  bool
			}
			if json.Unmarshal(v.Event, &result) == nil && result.Type == "response" && result.ID == "c1" {
				if !result.Success {
					t.Fatal("native extension command rejected")
				}
				responseSeen = true
			}
		case protocol.ConversationUpdate:
			liveSeq = v.CommitSeq
			for _, item := range v.Upserts {
				if item.Summary == "REAL_NATIVE_LIVE" {
					liveSeen = true
				}
			}
			e.sendFrame(&protocol.ConversationApplied{Ref: ref, ViewID: ready.ViewID, SourceEpoch: ready.SourceEpoch, CommitSeq: v.CommitSeq})
		case protocol.ConversationResync:
			t.Fatalf("unexpected real source resync %s", v.Reason)
		}
	}
	rangeRaw, _ := json.Marshal(protocol.ConversationHistoryRequest{Ref: ref, ViewID: ready.ViewID, RequestID: "native-range", Op: "live_range", Cursor: ready.WindowToken, AppliedSeq: &liveSeq})
	rangeReq, _ := http.NewRequestWithContext(ctx, http.MethodPost, e.hsrv.URL+"/conversation/history", bytes.NewReader(rangeRaw))
	rangeReq.Header.Set("Authorization", "Bearer test-token")
	rangeResponse, rangeErr := http.DefaultClient.Do(rangeReq)
	if rangeErr != nil {
		t.Fatal(rangeErr)
	}
	rangeData, rangeErr := io.ReadAll(io.LimitReader(rangeResponse.Body, 129<<10))
	rangeResponse.Body.Close()
	var covered protocol.ConversationLiveRangePage
	if rangeErr != nil || rangeResponse.StatusCode != 200 || len(rangeData) > 128<<10 || json.Unmarshal(rangeData, &covered) != nil || covered.SourceEpoch != ready.SourceEpoch || covered.BaseSnapshotSeq != *ready.SnapshotSeq || covered.ReadSeq < liveSeq || covered.More {
		t.Fatalf("real live range invalid status=%d bytes=%d err=%v", rangeResponse.StatusCode, len(rangeData), rangeErr)
	}
	found := false
	for _, record := range covered.Records {
		if record.Item != nil && record.Item.Summary == "REAL_NATIVE_LIVE" {
			found = true
		}
	}
	if !found {
		t.Fatal("same-view committed index did not recover real post-H native item")
	}
	t.Logf("op=live_range records=%d encoded_bytes=%d H=%d C=%d observed_L=%d", len(covered.Records), len(rangeData), covered.BaseSnapshotSeq, covered.ReadSeq, liveSeq)
	old := fetch("initial", ready.WindowToken, "")
	if old.Items[39].ID != initial.Items[39].ID {
		t.Fatal("live modified real immutable H")
	}
	e.sendFrame(&protocol.ConversationUnsubscribe{Ref: ref})
	e.conn.CloseNow()
	stopRead()
	manager.Close()
	still, err := native.NativeAgent(ctx)
	if err != nil || still.PID != process.PID {
		t.Fatal("view/Manager close killed native process")
	}
	if run("display-message", "-p", "-t", pane.PaneID, "#{pane_pipe}") != "0" {
		t.Fatal("native Manager leaked pipe-pane")
	}
	t.Logf("real installed Pi/native Manager/HTTP+WS PASS seed_records=1200 seed_bytes=%d max_ws_bytes=%d body_chunks=%d pong=3 native_pid_preserved=true private_root=%s", seed.Len(), maxWS.Load(), chunks, dir)
}
