package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFsAPINoFollowAndHiddenPolicy(t *testing.T) {
	workspace := t.TempDir()
	if err := os.MkdirAll(filepath.Join(workspace, "visible"), 0700); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{"visible/file.txt": "public", ".env": "synthetic-secret"} {
		if err := os.WriteFile(filepath.Join(workspace, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for name, target := range map[string]string{"linked-file": "visible/file.txt", "linked-dir": "visible"} {
		if err := os.Symlink(target, filepath.Join(workspace, name)); err != nil {
			t.Fatal(err)
		}
	}
	server := fsTestServer(workspace, "fixture")
	for _, tc := range []struct {
		path, code string
		status     int
	}{
		{"visible/file.txt", "", 200},
		{"visible\\file.txt", "bad_path", 400},
		{".env", "", 200},
		{"visible/.hidden/child", "not_found", 404},
		{"linked-file", "symlink_denied", 403},
		{"linked-dir/file.txt", "symlink_denied", 403},
	} {
		t.Run(tc.path, func(t *testing.T) {
			query := url.Values{"workspace": {workspace}, "path": {tc.path}}
			r := httptest.NewRequest("GET", "/api/fs/file?"+query.Encode(), nil)
			r.Header.Set("Authorization", "Bearer fixture")
			w := httptest.NewRecorder()
			server.Handler().ServeHTTP(w, r)
			if w.Code != tc.status {
				t.Fatalf("status=%d want=%d body=%q", w.Code, tc.status, w.Body.String())
			}
			if tc.path == ".env" && w.Body.String() != "synthetic-secret" {
				t.Fatal("hidden file bytes differ")
			}
			if tc.code != "" {
				var body struct{ Code string }
				if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || body.Code != tc.code {
					t.Fatalf("code=%q want=%q err=%v", body.Code, tc.code, err)
				}
				if strings.Contains(w.Body.String(), workspace) {
					t.Fatal("error disclosed the workspace")
				}
			}
		})
	}
	request := httptest.NewRequest("GET", "/api/fs/list?workspace="+url.QueryEscape(workspace), nil)
	request.Header.Set("Authorization", "Bearer fixture")
	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, request)
	var listing struct {
		Entries []fsEntry `json:"entries"`
		Total   int       `json:"total"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &listing); err != nil {
		t.Fatal(err)
	}
	if response.Code != 200 || listing.Total != 4 || len(listing.Entries) != 4 {
		t.Fatalf("list status=%d total=%d entries=%d", response.Code, listing.Total, len(listing.Entries))
	}
	hiddenSeen := false
	for _, entry := range listing.Entries {
		if entry.Name == ".env" {
			hiddenSeen = true
			if entry.Type != "file" || entry.Size != int64(len("synthetic-secret")) {
				t.Fatal("hidden file metadata differs")
			}
		}
		if entry.Type == "symlink" && (entry.Target != "" || entry.Size != 0 || entry.Preview != "") {
			t.Fatal("listing resolved a symbolic link")
		}
	}
	if !hiddenSeen {
		t.Fatal("hidden file missing from default listing")
	}
}

func TestFsNoFollowWalkKeepsTheOpenedDirectoryDuringSwap(t *testing.T) {
	workspace := t.TempDir()
	for name, content := range map[string]string{"visible": "public", ".hidden": "synthetic-secret"} {
		if err := os.Mkdir(filepath.Join(workspace, name), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(workspace, name, "payload.txt"), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	root, err := os.OpenRoot(workspace)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	anchor, err := fsOpenNoFollow(root, ".", true)
	if err != nil {
		t.Fatal(err)
	}
	defer anchor.Close()
	parent, err := fsOpenChild(anchor, "visible", true)
	if err != nil {
		t.Fatal(err)
	}
	defer parent.Close()
	if err := os.Rename(filepath.Join(workspace, "visible"), filepath.Join(workspace, "old-visible")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(".hidden", filepath.Join(workspace, "visible")); err != nil {
		t.Fatal(err)
	}
	leaf, err := fsOpenChild(parent, "payload.txt", false)
	if err != nil {
		t.Fatal(err)
	}
	defer leaf.Close()
	body, err := io.ReadAll(leaf)
	if err != nil || string(body) != "public" {
		t.Fatalf("opened parent was rebound: body=%q err=%v", body, err)
	}
	if next, err := fsOpenNoFollow(root, "visible/payload.txt", false); !errors.Is(err, fsErrSymlink) {
		if next != nil {
			next.Close()
		}
		t.Fatalf("fresh traversal followed the swapped hidden link: %v", err)
	}
	entry, err := fsEntryAt(anchor, "visible")
	if err != nil || entry.Type != "symlink" || entry.Size != 0 || entry.Target != "" {
		t.Fatalf("metadata followed a replaced entry: %+v err=%v", entry, err)
	}
}
