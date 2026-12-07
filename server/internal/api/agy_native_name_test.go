package api

import (
	"strings"
	"testing"
	"time"

	"github.com/agentmirror/agentmirror/internal/discovery"
	"github.com/agentmirror/agentmirror/internal/nodeprobe"
	"github.com/agentmirror/agentmirror/internal/protocol"
)

func TestAntigravityNativeNameOnlyChangesName(t *testing.T) {
	pane, obs := paneForName("antigravity", "unchanged OSC title", "antigravity", "tmux-session", 3)
	pane.Command = "antigravity"
	metadata := "nodeprobe metadata"
	obs.SessionName = &metadata
	before := sessionFromPane(pane, obs, "")
	after := sessionFromPane(pane, obs, "手动名称")
	if after.Name != "手动名称" {
		t.Fatalf("native name=%q", after.Name)
	}
	after.Name = before.Name
	if after != before {
		t.Fatalf("native title rewrote identity/metadata: before=%+v after=%+v", before, after)
	}
	for _, provider := range []string{"codex", "pi", "unknown", "Antigravity", "agy", "future-cli"} {
		obs.Provider = provider
		if got, want := sessionFromPane(pane, obs, "native"), sessionFromPane(pane, obs, ""); got != want {
			t.Fatalf("non-whitelisted provider %q consumed native name", provider)
		}
	}
}

func TestAntigravityNativeNameVerbatimCharacterTable(t *testing.T) {
	pane := discovery.Pane{WindowName: "antigravity", Command: "antigravity", CWD: "/work/project"}
	obs := nodeprobe.Observation{Provider: "antigravity"}
	for _, title := range []string{"a | b", "fix - login", `"q"`, "wip*", "bash", "● x", "  保留 空白  ", "🚀 é 中文", strings.Repeat("long-name-", 400)} {
		if got := displayName(pane, obs, title); got != title {
			t.Errorf("got %q want verbatim %q", got, title)
		}
	}
	if got := displayName(pane, obs, "\x00\x1b[31m名\x7f\u0085称\x1b[0m\t\n"); got != "[31m名称[0m" {
		t.Fatalf("control removal=%q", got)
	}
	for _, empty := range []string{"", "\x00\x1b\x7f\u009f", "   ", "\t\n \r", "\u3000\u00a0"} {
		if got := displayName(pane, obs, empty); got != "project" {
			t.Fatalf("empty override fallback=%q", got)
		}
	}
	pane.CWD = ""
	if got := displayName(pane, obs, ""); got != "未命名会话" {
		t.Fatalf("no project fallback=%q", got)
	}
}

func TestAntigravityNativeRenamePublishesOneDeltaAndLevel2Frame(t *testing.T) {
	pane, obs := paneForName("antigravity", "unchanged", "antigravity", "team", 3)
	pane.Command = "antigravity"
	model := &discovery.Model{Workspaces: []discovery.Workspace{{CWD: pane.CWD, Panes: []discovery.Pane{pane}}}}
	ref := sessionRef(pane)
	catalog := newSessionCatalog()
	conn := &wsConn{s: &Server{level2Heartbeat: time.Hour}, level2On: true, level2WS: pane.CWD, level2Epoch: 1}
	var previous *modelSnapshot
	for _, name := range []string{"initial", "changed | exact", "changed | exact", ""} {
		catalog.rebuild(model, map[string]nodeprobe.Observation{ref: obs}, map[string]string{ref: name})
		next := buildSnapshot(catalog)
		current := next.byRef[ref]
		if current != sessionFromPane(pane, obs, name) {
			t.Fatal("catalog and direct projection differ")
		}
		changed := previous == nil || previous.byRef[ref].Name != current.Name
		if previous != nil {
			delta := next.diff(previous)
			want := 0
			if changed {
				want = 1
			}
			if len(delta.ChangedSessions) != want || len(delta.AddedSessions)+len(delta.RemovedRefs)+len(delta.ChangedWorkspaces) != 0 {
				t.Fatalf("rename-only delta=%+v want %d changed session", delta, want)
			}
			old := previous.byRef[ref]
			unchanged := current
			unchanged.Name = old.Name
			if unchanged != old {
				t.Fatal("rename changed structural/status fields")
			}
		}
		output, _ := conn.level2Output(1, map[string][]protocol.Session{pane.CWD: {current}}, nil)
		if changed {
			frame, ok := output.(protocol.Level2Frame)
			if !ok || len(frame.Sessions) != 1 || frame.Sessions[0] != current {
				t.Fatalf("L2=%#v", output)
			}
		} else if output != nil {
			t.Fatalf("unchanged name emitted L2=%#v", output)
		}
		if duplicate, _ := conn.level2Output(1, map[string][]protocol.Session{pane.CWD: {current}}, nil); duplicate != nil {
			t.Fatal("one rename emitted more than one L2 frame")
		}
		previous = next
	}
}

func TestAntigravityNativeNotificationUsesIdenticalVerbatimProjection(t *testing.T) {
	pane, obs := paneForName("antigravity", "", "antigravity", "old-session", 0)
	pane.Command = "antigravity"
	for _, title := range []string{"native leader", "a | b", "● x", "\x1b原样\n"} {
		entry := &sessionEntry{pane: pane, observation: obs, native: title}
		if got, want := notificationAgentName(entry), sessionFromPane(pane, obs, title).Name; got != want {
			t.Fatalf("notification=%q session=%q", got, want)
		}
	}
}
