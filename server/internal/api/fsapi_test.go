package api

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/agentmirror/agentmirror/internal/discovery"
	"github.com/agentmirror/agentmirror/internal/protocol"
)

type fsTestToken string

func (token fsTestToken) ValidateToken(_ context.Context, candidate string) bool {
	return string(token) == candidate
}

func fsTestServer(workspace, token string) *Server {
	return &Server{
		tokenValidator: fsTestToken(token), fsSlots: make(chan struct{}, 8),
		snapshot: &modelSnapshot{byCWD: map[string]protocol.Workspace{workspace: {Cwd: workspace}}},
	}
}

func TestFsAPIConfinementAndStreaming(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "plain.txt"), []byte("0123456789"), 0600); err != nil {
		t.Fatal(err)
	}
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, "escape")); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(filepath.Join(root, "pipe"), 0600); err != nil {
		t.Fatal(err)
	}
	s := fsTestServer(root, "fixture")
	for _, tc := range []struct {
		name, method, route, path, token, byteRange string
		status                                      int
		body                                        string
	}{
		{"bytes", "GET", "file", "plain.txt", "fixture", "", 200, "0123456789"},
		{"range", "GET", "file", "plain.txt", "fixture", "bytes=2-4", 206, "234"},
		{"head", "HEAD", "file", "plain.txt", "fixture", "", 200, ""},
		{"auth-first", "GET", "file", "../outside", "", "", 401, ""},
		{"bad-path", "GET", "file", "../outside", "fixture", "", 400, ""},
		{"outside", "GET", "list", "escape", "fixture", "", 403, ""},
		{"fifo", "GET", "file", "pipe", "fixture", "", 409, ""},
		{"not-dir", "GET", "list", "plain.txt", "fixture", "", 409, ""},
		{"not-found", "GET", "file", "missing", "fixture", "", 404, ""},
		{"method", "POST", "file", "plain.txt", "fixture", "", 405, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			query := url.Values{"workspace": {root}, "path": {tc.path}}
			r := httptest.NewRequest(tc.method, "/api/fs/"+tc.route+"?"+query.Encode(), nil)
			if tc.token != "" {
				r.Header.Set("Authorization", "Bearer "+tc.token)
			}
			r.Header.Set("Range", tc.byteRange)
			w := httptest.NewRecorder()
			s.Handler().ServeHTTP(w, r)
			if w.Code != tc.status {
				t.Fatalf("status=%d want=%d body=%s", w.Code, tc.status, w.Body.String())
			}
			if tc.status < 300 && w.Body.String() != tc.body {
				t.Fatalf("body=%q want=%q", w.Body.String(), tc.body)
			}
			if tc.status < 300 && !strings.HasPrefix(w.Header().Get("Content-Disposition"), "attachment;") {
				t.Fatal("missing attachment disposition")
			}
		})
	}
}

func TestFsAPIListBoundAndBusy(t *testing.T) {
	root := t.TempDir()
	for i := 5000; i >= 0; i-- {
		if err := os.WriteFile(filepath.Join(root, fmt.Sprintf("%04d.txt", i)), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	s := fsTestServer(root, "fixture")
	request := func() *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", "/api/fs/list?workspace="+url.QueryEscape(root), nil)
		r.Header.Set("Authorization", "Bearer fixture")
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, r)
		return w
	}
	w := request()
	var result struct {
		Entries   []fsEntry `json:"entries"`
		Total     int       `json:"total"`
		Truncated bool      `json:"truncated"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if w.Code != 200 || result.Total != 5001 || !result.Truncated || len(result.Entries) != 5000 || result.Entries[0].Name != "0000.txt" || result.Entries[4999].Name != "4999.txt" {
		t.Fatalf("listing: status=%d total=%d entries=%d truncated=%v", w.Code, result.Total, len(result.Entries), result.Truncated)
	}
	for i := 0; i < cap(s.fsSlots); i++ {
		s.fsSlots <- struct{}{}
	}
	w = request()
	if w.Code != 429 || w.Header().Get("Retry-After") != "1" {
		t.Fatalf("busy status=%d retry=%q", w.Code, w.Header().Get("Retry-After"))
	}
}

// TestWorkspaceFileHTTPFixture is an opt-in, loopback-only independent-suite harness.
// No production daemon/discovery, real tokens, or user tmux are involved.
func TestWorkspaceFileHTTPFixture(t *testing.T) {
	root, ready := os.Getenv("WFM_FIXTURE_ROOT"), os.Getenv("WFM_FIXTURE_READY")
	if root == "" || ready == "" {
		t.Skip("isolated HTTP fixture not requested")
	}
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		t.Fatal(err)
	}
	token := hex.EncodeToString(secret)
	tokenFile := ready + ".token"
	if err := os.WriteFile(tokenFile, []byte(token), 0600); err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tokenFile)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	var topology struct {
		Socket         string `json:"socket"`
		SocketVerified string `json:"socket_path_verified"`
		Session        string `json:"session"`
		AppRoot        string `json:"app_root"`
		Panes          []struct {
			PaneID    string `json:"ref_pane"`
			Workspace string `json:"workspace"`
		} `json:"panes"`
	}
	config, err := os.ReadFile(os.Getenv("WFM_FIXTURE_TOPOLOGY"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(config, &topology); err != nil {
		t.Fatal(err)
	}
	if topology.Socket != topology.SocketVerified || !strings.HasPrefix(topology.Socket, filepath.Dir(ready)+string(os.PathSeparator)) {
		t.Fatal("fixture socket is not self-verified inside this node")
	}
	model := &discovery.Model{}
	refs := make(map[string]string)
	for _, pane := range topology.Panes {
		if pane.Workspace != root && pane.Workspace != topology.AppRoot {
			t.Fatal("unapproved fixture workspace")
		}
		model.Workspaces = append(model.Workspaces, discovery.Workspace{
			CWD: pane.Workspace,
			Panes: []discovery.Pane{{Socket: topology.Socket, Session: topology.Session, PaneID: pane.PaneID,
				CWD: pane.Workspace, Command: "cat", Width: 100, Height: 32}},
		})
		refs[pane.Workspace] = topology.Socket + "\x1f" + pane.PaneID
	}
	const hostID = "5f908a87-fdd3-4775-8d72-1a98fd062ef9"
	port := listener.Addr().(*net.TCPAddr).Port
	apiServer := NewServer(Options{
		Token: token, HostID: hostID, HostName: "Workspace Files Fixture", ListenPort: port,
		AddressProvider: func() []net.IP { return []net.IP{net.ParseIP("10.0.2.2"), net.ParseIP("127.0.0.1")} },
		Discoverer:      scriptedDiscoverer{model: model}, DiscoverySocketDirs: []string{},
		ListInterval: time.Hour, DisableNotifications: true,
	})
	defer apiServer.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	apiServer.ensureInitialScan(ctx)
	cancel()
	snapshot, _ := apiServer.currentSnapshot()
	for workspace := range refs {
		if snapshot == nil {
			t.Fatal("fixture did not publish L1")
		}
		if _, ok := snapshot.byCWD[workspace]; !ok {
			t.Fatal("fixture root missing from L1")
		}
	}
	server := &http.Server{Handler: apiServer.Handler(), ReadHeaderTimeout: 5 * time.Second}
	defer server.Close()
	timer := time.AfterFunc(45*time.Minute, func() { _ = server.Close() })
	defer timer.Stop()
	data, err := json.Marshal(map[string]any{
		"base_url": "http://" + listener.Addr().String(), "workspace": root,
		"pid": os.Getpid(), "token_file": tokenFile,
		"mode": "WS_FS_NOFOLLOW", "host_id": hostID,
		"android_base_url": fmt.Sprintf("http://10.0.2.2:%d", port),
		"android_ws_url":   fmt.Sprintf("ws://10.0.2.2:%d/ws", port),
		"refs":             refs, "tmux_socket": topology.Socket, "tmux_session": topology.Session,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ready, data, 0600); err != nil {
		t.Fatal(err)
	}
	if err := server.Serve(listener); err != nil && err != http.ErrServerClosed {
		t.Fatal(err)
	}
}
