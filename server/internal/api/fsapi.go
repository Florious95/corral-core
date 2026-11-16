package api

import (
	"container/heap"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"unicode/utf8"
)

const fsListLimit = 5000

type fsEntry struct {
	Name    string `json:"name"`
	Type    string `json:"type"`
	Target  string `json:"target,omitempty"`
	Size    int64  `json:"size"`
	MtimeMS int64  `json:"mtime_ms"`
	Preview string `json:"preview,omitempty"`
}

// A max-heap retains the first 5000 byte-sorted names without buffering a huge directory.
type fsNames []string

func (h fsNames) Len() int           { return len(h) }
func (h fsNames) Less(i, j int) bool { return h[i] > h[j] }
func (h fsNames) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *fsNames) Push(x any)        { *h = append(*h, x.(string)) }
func (h *fsNames) Pop() any {
	x := (*h)[len(*h)-1]
	*h = (*h)[:len(*h)-1]
	return x
}

func fsPathValid(name string) bool {
	if !utf8.ValidString(name) || len(name) > 4096 || strings.ContainsRune(name, 0) || !filepath.IsLocal(name) {
		return false
	}
	for _, part := range strings.Split(name, "/") {
		if part == "" || part == "." || part == ".." {
			return false
		}
	}
	return true
}

func fsType(info fs.FileInfo) string {
	switch {
	case info.IsDir():
		return "dir"
	case info.Mode().IsRegular():
		return "file"
	default:
		return "other"
	}
}

func fsPreview(name string) string {
	switch strings.ToLower(strings.TrimPrefix(filepath.Ext(name), ".")) {
	case "md", "markdown":
		return "markdown"
	case "html", "htm":
		return "html"
	case "png", "jpg", "jpeg", "gif", "webp", "heic", "ico", "bmp", "tiff", "pdf", "zip", "gz", "tgz", "bz2", "xz", "7z", "rar", "tar", "jar", "apk", "aab", "dex", "so", "dylib", "a", "o", "class", "wasm", "exe", "dll", "bin", "dmg", "iso", "mp3", "mp4", "m4a", "mov", "avi", "mkv", "wav", "flac", "ogg", "ttf", "otf", "woff", "woff2", "sqlite", "db":
		return "none"
	default:
		return "text"
	}
}

func fsError(w http.ResponseWriter, status int, code string) {
	writeUploadError(w, status, code, strings.ReplaceAll(code, "_", " "))
}

func fsIOError(w http.ResponseWriter, err error) {
	var pe *os.PathError
	outside := errors.As(err, &pe) && pe.Err.Error() == "path escapes from parent"
	switch {
	case outside || errors.Is(err, syscall.ELOOP):
		fsError(w, http.StatusForbidden, "outside_workspace")
	case errors.Is(err, fs.ErrPermission):
		fsError(w, http.StatusForbidden, "permission_denied")
	case errors.Is(err, fs.ErrNotExist):
		fsError(w, http.StatusNotFound, "not_found")
	default:
		fsError(w, http.StatusInternalServerError, "io_error")
	}
}

// withFs confines every access to a published workspace and bounds concurrent file handles.
// @contract
// @pre Bearer authentication precedes query parsing and filesystem access
// @post serve only receives an opened, type-checked fd contained by os.Root
// @err fixed JSON reasons never disclose a path, token, or workspace
// @inv no writes, subprocesses, background goroutines, or arbitrary workspace roots
func (s *Server) withFs(w http.ResponseWriter, r *http.Request, directory bool, serve func(*os.Root, *os.File, string, string)) {
	w.Header().Set("Cache-Control", "private, no-store")
	token, reason := uploadBearerToken(r)
	if reason == "" && !s.tokenValidator.ValidateToken(r.Context(), token) {
		reason = "invalid token"
	}
	if reason != "" {
		w.Header().Set("WWW-Authenticate", "Bearer")
		writeUploadError(w, http.StatusUnauthorized, "unauthorized", reason)
		return
	}
	query := r.URL.Query()
	workspace := query.Get("workspace")
	name := query.Get("path")
	if workspace == "" || len(query["workspace"]) > 1 || len(query["path"]) > 1 || (!directory && name == "") {
		fsError(w, http.StatusBadRequest, "bad_request")
		return
	}
	if name != "" && !fsPathValid(name) {
		fsError(w, http.StatusBadRequest, "bad_path")
		return
	}
	snapshot, _ := s.currentSnapshot()
	published := false
	if snapshot != nil {
		_, published = snapshot.byCWD[workspace]
	}
	if !published || !filepath.IsAbs(workspace) {
		fsError(w, http.StatusNotFound, "workspace_not_found")
		return
	}
	select {
	case s.fsSlots <- struct{}{}:
		defer func() { <-s.fsSlots }()
	default:
		w.Header().Set("Retry-After", "1")
		fsError(w, http.StatusTooManyRequests, "busy")
		return
	}
	root, err := os.OpenRoot(workspace)
	if err != nil {
		fsIOError(w, err)
		return
	}
	defer root.Close()
	local := name
	if local == "" {
		local = "."
	}
	mismatch := func(info fs.FileInfo) bool {
		return (directory && !info.IsDir()) || (!directory && !info.Mode().IsRegular())
	}
	typeError := func() {
		code := "not_a_file"
		if directory {
			code = "not_a_directory"
		}
		fsError(w, http.StatusConflict, code)
	}
	f, err := root.OpenFile(local, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		// Unix sockets/devices may refuse open before we can fstat the fd.
		if info, statErr := root.Stat(local); statErr == nil && mismatch(info) {
			typeError()
		} else {
			fsIOError(w, err)
		}
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		fsIOError(w, err)
		return
	}
	if mismatch(info) {
		typeError()
		return
	}
	serve(root, f, workspace, name)
}

// handleFsList enumerates one level; sorting/truncation uses bounded name storage.
// @contract
// @pre withFs authenticated and confined the opened directory
// @post at most 5000 byte-sorted entries; total counts all direct children
// @err filesystem failures use the wfm.v1 fixed JSON error model
// @inv listing reads metadata only, including for preview hints
func (s *Server) handleFsList(w http.ResponseWriter, r *http.Request) {
	s.withFs(w, r, true, func(root *os.Root, f *os.File, workspace, name string) {
		names := fsNames{}
		total := 0
		for {
			if r.Context().Err() != nil {
				return
			}
			batch, err := f.Readdirnames(256)
			for _, child := range batch {
				total++
				if len(names) < fsListLimit {
					heap.Push(&names, child)
				} else if child < names[0] {
					names[0] = child
					heap.Fix(&names, 0)
				}
			}
			if err == io.EOF {
				break
			}
			if err != nil {
				fsIOError(w, err)
				return
			}
		}
		sort.Strings(names)
		entries := make([]fsEntry, 0, len(names))
		for _, child := range names {
			local := filepath.Join(name, child)
			info, err := root.Lstat(local)
			if err != nil {
				fsIOError(w, err)
				return
			}
			entry := fsEntry{Name: child, Type: fsType(info), MtimeMS: info.ModTime().UnixMilli()}
			if info.Mode()&os.ModeSymlink != 0 {
				entry.Type = "symlink"
				target, err := root.Stat(local)
				switch {
				case err == nil:
					entry.Target = fsType(target)
					info = target
					entry.MtimeMS = target.ModTime().UnixMilli()
				case errors.Is(err, fs.ErrNotExist):
					entry.Target = "broken"
				default:
					entry.Target = "outside"
				}
			}
			if entry.Type == "file" || entry.Target == "file" {
				entry.Size, entry.Preview = info.Size(), fsPreview(child)
			}
			entries = append(entries, entry)
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(struct {
			Workspace string    `json:"workspace"`
			Path      string    `json:"path"`
			Entries   []fsEntry `json:"entries"`
			Total     int       `json:"total"`
			Truncated bool      `json:"truncated"`
		}{workspace, name, entries, total, total > fsListLimit})
	})
}

// handleFsFile streams opaque attachment bytes, including native HEAD/Range handling.
// @contract
// @pre withFs authenticated and confined a regular opened file
// @post no full-file buffer; raw bytes, safe attachment headers, native HTTP ranges
// @err ServeContent owns 416/conditional responses; opening uses fixed JSON errors
// @inv HTML is never served inline and response headers never contain credentials
func (s *Server) handleFsFile(w http.ResponseWriter, r *http.Request) {
	s.withFs(w, r, false, func(_ *os.Root, f *os.File, _, name string) {
		info, err := f.Stat()
		if err != nil {
			fsIOError(w, err)
			return
		}
		filename := filepath.Base(name)
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": filename}))
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "sandbox; default-src 'none'")
		http.ServeContent(w, r, filename, info.ModTime(), f)
	})
}
