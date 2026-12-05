package discovery

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// paneFormat is the tmux format string used to enumerate every pane of a
// server in one query. Fields use the unit-separator byte so values containing
// "|" remain opaque; the penultimate field is "<width>x<height>" and the last
// is #{window_name}. The chosen fields are the two-level model inputs: session
// name (label only), window index, pane id, cwd (grouping key), foreground
// command, pane pid (state-wiring additive input, task fix-state-wiring), pane
// title (OSC-title state signal, task fix-state-detection), dimensions, and
// window name (display label task fix-session-alias: tmux window names carry
// the meaningful per-window labels — e.g. "wiki-r5-acceptance-tester" — where
// the session name is a whole-team name like "team-refactor-maintainability").
// A managed worker can briefly lose its process cwd during replacement.
// Preserve its real workspace through the saved cwd before filtering unknowns.
const paneFormat = "#{session_name}\x1f#{window_index}\x1f#{pane_id}\x1f#{?pane_current_path,#{pane_current_path},#{@corral_cwd}}\x1f#{pane_current_command}\x1f#{pane_pid}\x1f#{pane_title}\x1f#{pane_width}x#{pane_height}\x1f#{window_name}"

// socketTimeout bounds a single tmux query against a single socket so a hung
// server cannot stall the whole scan. A server that does not answer within
// this budget is treated as unreachable and skipped.
const socketTimeout = 5 * time.Second

type socketClass struct {
	allowed bool
	name    string
}

// classifySocketDirectory is intentionally evaluated before ReadDir. A
// tmux-<other uid> directory is outside this daemon's discovery object and
// must not even have its entries considered for a tmux child process.
func classifySocketDirectory(dir string) socketClass {
	base := filepath.Base(filepath.Clean(dir))
	current := "tmux-" + strconv.Itoa(os.Getuid())
	if base != current {
		if strings.HasPrefix(base, "tmux-") {
			return socketClass{name: "other_uid_directory"}
		}
		return socketClass{name: "unknown_directory"}
	}
	return socketClass{allowed: true, name: "current_uid_directory"}
}

func tmuxEnvSocket() string {
	value := os.Getenv("TMUX")
	if value == "" {
		return ""
	}
	return filepath.Clean(strings.SplitN(value, ",", 2)[0])
}

func pathHasIsolatedAncestor(path string) bool {
	clean := filepath.Clean(path)
	parts := strings.Split(clean, string(os.PathSeparator))
	for i := 0; i < len(parts); i++ {
		if base := parts[i]; strings.HasPrefix(base, "e2e-") || strings.HasPrefix(base, "agentmirror-tmux-test-") {
			return true
		}
		if i+3 < len(parts) && parts[i] == ".team" && parts[i+1] == "nodes" && parts[i+3] == "tmp" {
			return true
		}
	}
	return false
}

// classifySocket runs without touching the socket. Its result is the sole
// gate before probeSocket and scanServer, so forbidden candidates cannot
// cause even a tmux child process as a side effect of classification.
func classifySocket(path string) socketClass {
	clean := filepath.Clean(path)
	base := filepath.Base(clean)
	if strings.HasPrefix(base, "test-") || strings.HasPrefix(base, "e2e-") || pathHasIsolatedAncestor(clean) {
		return socketClass{name: "isolated_path"}
	}
	if clean == tmuxEnvSocket() && tmuxEnvSocket() != "" {
		return socketClass{allowed: true, name: "tmux_env_socket"}
	}
	if base == "default" {
		return socketClass{allowed: true, name: "default_socket"}
	}
	// The parent directory is already restricted to this uid's tmux directory;
	// a user-created server may use any socket basename, not only "default" or
	// the socket selected by TMUX. Keep isolated fixture names excluded above.
	return socketClass{allowed: true, name: "user_socket"}
}

func logSocketDecision(logger *slog.Logger, path string, decision socketClass) {
	action := "skip"
	if decision.allowed {
		action = "allow"
	}
	logger.Debug("discovery: socket classification", "socket", path, "path", path,
		"classification", decision.name, "action", action)
}

// Discover scans every tmux server socket on the host and aggregates the panes
// into the two-level workspace model (requirements 001 and 002). It walks
// DefaultSocketDirs(), skipping unreachable or stale sockets so one dead server
// never fails the scan. The returned Model is a pure-data snapshot; no caching
// is performed.
// @contract
// @pre ctx 必须非 nil；logger 可为 nil（内部替换为丢弃日志的 handler）
// @post 返回一次全新快照 Model；不可达或过期的 socket 被跳过，单点故障不中止扫描
// @err ctx 取消或超时时返回 ctx.Err()
// @inv 不做缓存，每次调用重新扫描
func Discover(ctx context.Context, logger *slog.Logger) (*Model, error) {
	return DiscoverWithDirs(ctx, logger, DefaultSocketDirs())
}

// DiscoverWithDirs is Discover over an explicit list of socket directories,
// used by callers that need to override the discovery surface (tests inject
// isolated TMUX_TMPDIR trees here so no real socket is ever touched).
// @contract
// @pre ctx 必须非 nil；socketDirs 为要扫描的目录列表，可为空
// @post 返回一次全新快照 Model；每个目录内不可达或过期的 socket 被跳过
// @err ctx 取消或超时时返回 ctx.Err()；目录读取失败仅记日志并跳过，不返回错误
// @inv 模型不缓存；空 socketDirs 返回空 Model 且 error 为 nil。不可达 socket 的探活失败会按 path+inode 短期记忆，以免每 tick fork tmux。
func DiscoverWithDirs(ctx context.Context, logger *slog.Logger, socketDirs []string) (*Model, error) {
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	var panes []Pane
	for _, dir := range socketDirs {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		dirDecision := classifySocketDirectory(dir)
		if !dirDecision.allowed {
			logSocketDecision(logger, dir, dirDecision)
			continue
		}
		sockets, err := listSocketFiles(dir)
		if err != nil {
			logger.Debug("discovery: skipping socket directory", "dir", dir, "err", err)
			continue
		}
		for _, sock := range sockets {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			decision := classifySocket(sock)
			logSocketDecision(logger, sock, decision)
			if !decision.allowed {
				continue
			}
			ok, ident, err := probeSocket(sock)
			if err != nil {
				logger.Debug("discovery: skipping unreachable socket", "socket", sock, "err", err)
				continue
			}
			if !ok {
				continue
			}
			ps, err := scanServer(ctx, sock, logger)
			if err != nil {
				// A canceled caller says nothing about socket health. Do not
				// poison later scans or return a partially discovered model.
				if err := ctx.Err(); err != nil {
					return nil, err
				}
				// Probe succeeded but tmux still failed (raced to death, or
				// hung past socketTimeout). Remember it so the next tick does
				// not pay another fork.
				markStale(sock, ident)
				logger.Debug("discovery: skipping unreachable socket", "socket", sock, "err", err)
				continue
			}
			clearStale(sock)
			panes = append(panes, ps...)
		}
	}
	return buildModel(panes), nil
}

// DefaultSocketDirs returns the socket directories the scan walks:
// the $TMUX_TMPDIR override tree if set, plus the platform defaults
// /tmp/tmux-<uid> and /private/tmp/tmux-<uid> (macOS resolves /tmp to
// /private/tmp, so both spellings are scanned but de-duplicated). Duplicate
// paths that resolve to the same directory are listed once so panes are never
// double-counted.
// @contract
// @pre none（无外部前置条件）
// @post 返回目录列表去重（EvalSymlinks 解析后相同即只列一次）；列表永不为空，至少含平台默认目录
// @err none（不返回错误；无法解析的路径按原样收录，由扫描时跳过）
// @inv 不触发任何 tmux 调用，纯本地路径计算
func DefaultSocketDirs() []string {
	uid := "tmux-" + strconv.Itoa(os.Getuid())
	var raw []string
	if d := os.Getenv("TMUX_TMPDIR"); d != "" {
		raw = append(raw, filepath.Join(d, uid))
	}
	raw = append(raw, filepath.Join("/tmp", uid), filepath.Join("/private/tmp", uid))

	seen := make(map[string]bool)
	dirs := make([]string, 0, len(raw))
	for _, d := range raw {
		resolved, err := filepath.EvalSymlinks(d)
		if err != nil {
			resolved = filepath.Clean(d) // dir may not exist; keep it, scan will skip
		}
		if seen[resolved] {
			continue
		}
		seen[resolved] = true
		dirs = append(dirs, d)
	}
	return dirs
}

// listSocketFiles returns every non-directory entry of one tmux socket
// directory. A missing directory is returned as an error so the caller can
// skip it; a directory holding only stale sockets still yields entries, and
// whether they are connectable is decided by scanServer.
func listSocketFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	sockets := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		sockets = append(sockets, filepath.Join(dir, e.Name()))
	}
	return sockets, nil
}

// scanServer enumerates every pane of the tmux server listening on socketPath.
// Any failure to connect (stale socket, refused connection, no server running)
// is returned as an error for the caller to skip — a dead socket is expected
// (tmux does not unlink its socket on exit) and must never abort the scan.
func scanServer(ctx context.Context, socketPath string, logger *slog.Logger) ([]Pane, error) {
	if scanServerHook != nil {
		scanServerHook(socketPath)
	}
	// Bound one query so a hung server cannot stall the whole scan.
	ctx, cancel := context.WithTimeout(ctx, socketTimeout)
	defer cancel()

	argv := []string{"tmux", "-S", socketPath, "list-panes", "-a", "-F", paneFormat}
	logger.Debug("discovery: invoking tmux", "socket", socketPath, "path", socketPath,
		"classification", "allowed", "action", "list-panes", "argv", argv)
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	// tmux passes output descriptors to its server. Killing a client does not
	// close copies retained by a stopped server; bound os/exec's pipe drain too.
	cmd.WaitDelay = 250 * time.Millisecond
	// Strip TMUX so tmux never trips the nested-session guard and refuses to
	// run (this daemon legitimately runs attached to tmux itself).
	cmd.Env = envWithout(os.Environ(), "TMUX")

	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("query tmux on %s: %w: %s", socketPath, err, strings.TrimSpace(string(out)))
	}

	var panes []Pane
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line == "" {
			continue
		}
		p, ok := parsePaneLine(line)
		if !ok {
			logger.Debug("discovery: skipping unparsable pane line", "socket", socketPath, "line", line)
			continue
		}
		if p.CWD == "" {
			// Dead keepalive panes may have neither a process cwd nor a saved
			// workspace. Keep replacement panes with a valid @corral_cwd.
			continue
		}
		// The pane must know which server it lives on so a later consumer can
		// address its bridge: PaneID is only unique within one tmux server,
		// and this host runs many (requirement 001). Socket is set here, at
		// the point the socket path is still in scope, and never dropped
		// before the model is built.
		p.Socket = socketPath
		panes = append(panes, p)
	}
	return panes, nil
}

// parsePaneLine parses one line of paneFormat output into a Pane. Production
// framing uses the unit-separator byte; the pipe fallback preserves old test
// and fixture output while callers transition to paneFormat. Empty fields are
// retained by strings.Split. It returns ok=false for malformed lines (wrong
// field count or a non-integer dimension) so the caller can skip the offending
// pane without failing the whole scan.
func parsePaneLine(line string) (Pane, bool) {
	parts := splitPaneFields(line)
	if len(parts) != 9 {
		return Pane{}, false
	}

	win, err := strconv.Atoi(parts[1])
	if err != nil {
		return Pane{}, false
	}
	// PanePID is additive (state-wiring input). A missing or non-numeric PID
	// degrades the pane to PID 0; the consumer treats 0 as "no process tree"
	// and identifies by command/title alone — never a scan failure (008).
	pid, err := strconv.Atoi(parts[5])
	if err != nil {
		pid = 0
	}
	dims := strings.SplitN(parts[7], "x", 2)
	if len(dims) != 2 {
		return Pane{}, false
	}
	width, err := strconv.Atoi(dims[0])
	if err != nil {
		return Pane{}, false
	}
	height, err := strconv.Atoi(dims[1])
	if err != nil {
		return Pane{}, false
	}

	return Pane{
		Session:     parts[0],
		WindowIndex: win,
		WindowName:  parts[8],
		PaneTitle:   parts[6],
		PaneID:      parts[2],
		CWD:         parts[3],
		Command:     parts[4],
		PanePID:     pid,
		Width:       width,
		Height:      height,
	}, true
}

// splitPaneFields prefers the real unit-separator byte used on macOS tmux.
// Linux tmux 3.4/3.5 prints that control byte as a literal \037 octal escape,
// which must be split before the pipe fallback: Codex/Pi titles contain `|`
// and would otherwise be discarded as the wrong field count.
func splitPaneFields(line string) []string {
	switch {
	case strings.Contains(line, "\x1f"):
		return strings.Split(line, "\x1f")
	case strings.Contains(line, `\037`):
		return strings.Split(line, `\037`)
	default:
		return strings.Split(line, "|")
	}
}

// envWithout returns the process environment with the named variable removed.
func envWithout(environ []string, name string) []string {
	prefix := name + "="
	out := make([]string, 0, len(environ))
	for _, kv := range environ {
		if strings.HasPrefix(kv, prefix) {
			continue
		}
		out = append(out, kv)
	}
	return out
}

// --- stale-socket probe cache (2026-08-23 idle CPU) -------------------------
//
// Production listed every file in the tmux socket dir and fork/exec'd
// `tmux list-panes` against each one. Dead sockets fail fast at connect, but
// 140 of those forks every 2s still burned ~23% idle CPU. Probe with
// net.DialTimeout first; only a listening socket pays a tmux child. Failures
// are remembered by path+inode/mtime so a replaced file (dead → live) is
// retried immediately; a still-dead inode is retried after staleTTL.

type fileIdent struct {
	dev   uint64
	ino   uint64
	mtime int64
}

type staleRec struct {
	until time.Time
	ident fileIdent
}

var (
	staleMu    sync.Mutex
	staleCache = map[string]staleRec{}
	staleTTL   = 30 * time.Second
	probeTO    = 80 * time.Millisecond
	// scanServerHook is a test seam: production leaves it nil.
	scanServerHook func(socketPath string)
)

func resetStaleCache() {
	staleMu.Lock()
	staleCache = map[string]staleRec{}
	staleMu.Unlock()
}

func identOf(fi os.FileInfo) fileIdent {
	id := fileIdent{mtime: fi.ModTime().UnixNano()}
	if st, ok := fi.Sys().(*syscall.Stat_t); ok {
		id.dev = uint64(st.Dev)
		id.ino = uint64(st.Ino)
	}
	return id
}

func isStaleCached(path string, ident fileIdent) bool {
	staleMu.Lock()
	defer staleMu.Unlock()
	r, ok := staleCache[path]
	if !ok {
		return false
	}
	if r.ident != ident || time.Now().After(r.until) {
		delete(staleCache, path)
		return false
	}
	return true
}

func markStale(path string, ident fileIdent) {
	staleMu.Lock()
	defer staleMu.Unlock()
	staleCache[path] = staleRec{until: time.Now().Add(staleTTL), ident: ident}
}

func clearStale(path string) {
	staleMu.Lock()
	delete(staleCache, path)
	staleMu.Unlock()
}

// probeSocket reports whether sock is a listening unix socket worth handing to
// tmux. ok=false with err=nil means "skip silently" (not a socket, or recently
// confirmed dead with the same inode). ok=false with err!=nil is a fresh miss
// that has already been entered in the stale cache.
func probeSocket(path string) (ok bool, ident fileIdent, err error) {
	fi, err := os.Lstat(path)
	if err != nil {
		return false, fileIdent{}, err
	}
	if fi.Mode()&os.ModeSocket == 0 {
		return false, fileIdent{}, nil
	}
	ident = identOf(fi)
	if isStaleCached(path, ident) {
		return false, ident, nil
	}
	c, err := net.DialTimeout("unix", path, probeTO)
	if err != nil {
		markStale(path, ident)
		return false, ident, err
	}
	_ = c.Close()
	return true, ident, nil
}
