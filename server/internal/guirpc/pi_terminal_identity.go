package guirpc

// A Pi terminal UI has no state query, and Pi keeps no record of which session
// a running TUI holds. Several Pi processes sharing a working directory is the
// normal workflow, so peers never block a conversion: each live Pi's evidence
// (an exact selection, the name its lifecycle channel publishes, the session its
// launch created) accounts for its own session, and this terminal takes, among
// the rest, the newest written since launch or, while some peer stays
// unaccounted for, the session its own launch opened.
// @consumes internal/bridge
// @contract
// @pre current is the verified foreground Pi in TUI mode; the pane cwd is its working directory
// @post an exact session, an explicit not-yet-written ID, or a fresh session when nothing was persisted
// @err an unmatched selection or a picker launch with nothing written refuses with a reason
// @inv read-only; never terminal text; never another workspace's session; other Pi processes never refuse

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/agentmirror/agentmirror/internal/bridge"
)

// Host process inspection, replaceable by tests.
var (
	piPeers      = bridge.PiPeers
	processBirth = bridge.ProcessBirth
	piChannel    = piChannelName
)

// piLaunchWindow bounds how soon after its process start Pi creates the session a launch opens.
const piLaunchWindow = 10 * time.Second

type piTerminalIdentity struct {
	id, file   string
	explicitID bool // Pi creates this exact ID lazily: launch with the explicit session-ID option
	fresh      bool // this process persisted nothing: the structured agent starts a new session
}

// resolvePiTerminal names the session the terminal Pi holds; reported is the ID
// this daemon last resumed it with, standing in for a launch that shows none.
func (s *session) resolvePiTerminal(ctx context.Context, current bridge.NativeProcess, reported string) (piTerminalIdentity, error) {
	var none piTerminalIdentity
	launch, err := bridge.ParsePiLaunch(current.Args)
	if err != nil {
		return none, errors.New("终端 Pi 的启动参数无法安全保留，未切换")
	}
	if launch.NoSession {
		return none, errors.New("终端 Pi 以 --no-session 运行，会话未持久化，无法转为原生对话")
	}
	cwd := s.pane.CWD
	dir, err := piSessionDir(current, cwd, "")
	if err != nil {
		return none, errors.New("无法定位当前目录的 Pi 会话目录，未切换")
	}
	files, err := listPiSessionHeads(ctx, dir, cwd)
	if err != nil {
		return none, errors.New("无法读取当前目录的 Pi 历史会话：" + sessionStoreError(err))
	}
	birth, err := processBirth(current.PID)
	if err != nil {
		return none, errors.New("终端 Pi 进程身份已改变，未切换")
	}
	// Newest first; names are read on demand, as transcripts dwarf the headers.
	modified := make([]time.Time, len(files))
	var order []int
	for i := range files {
		if info, err := os.Stat(files[i].path); err == nil {
			modified[i] = info.ModTime()
			order = append(order, i)
		}
	}
	sort.SliceStable(order, func(a, b int) bool { return modified[order[a]].After(modified[order[b]]) })
	names := map[string]string{}
	nameOf := func(f *piSessionFile) string {
		name, ok := names[f.path]
		if !ok {
			var err error
			if name, err = piSessionLastName(f.path); err != nil {
				name = "\x00" // unreadable: matches no published name
			}
			names[f.path] = name
		}
		return name
	}
	// Peers only add evidence. Without the process table every peer is unaccounted for.
	ambiguous := 0
	peers, err := piPeers(ctx, cwd, current.PID)
	if err != nil {
		ambiguous++
	}
	births := map[int]time.Time{current.PID: birth}
	for _, peer := range peers {
		if at, err := processBirth(peer.PID); err == nil {
			births[peer.PID] = at
		}
	}
	// bornTo is the live Pi whose launch created f: the latest started within the window before it.
	bornTo := func(f piSessionFile) int {
		created, owner, at := time.UnixMilli(f.Created), 0, time.Time{}
		for pid, b := range births {
			if b.Before(created.Add(time.Millisecond)) && created.Sub(b) <= piLaunchWindow && b.After(at) {
				owner, at = pid, b
			}
		}
		return owner
	}
	claimed := map[string]bool{}
	newest := func(keep func(int) bool) *piSessionFile {
		for _, i := range order {
			if !claimed[filepath.Clean(files[i].path)] && keep(i) {
				return &files[i]
			}
		}
		return nil
	}
	var bridged map[int]string
	if s.bridgedPi != nil {
		bridged = s.bridgedPi()
	}
	var erased []bridge.PiPeer
	for _, peer := range peers {
		if file, ok := bridged[peer.PID]; ok {
			claimed[filepath.Clean(file)] = true // its structured agent reported this session
			continue
		}
		other, err := bridge.ParsePiLaunch(peer.Args)
		if selected, ok := matchPiSelection(files, other.Session, other.SessionID, dir, cwd); len(peer.Args) > 0 && err == nil && ok {
			claimed[filepath.Clean(selected.path)] = true
			continue
		}
		erased = append(erased, peer)
	}
	for _, peer := range erased {
		at, alive := births[peer.PID]
		if !alive {
			continue // exited since the scan
		}
		if name, ok := piChannel(peer.PID, at); ok && name != "" {
			// The newest session of the published name written since the peer started is the one it holds.
			if f := newest(func(i int) bool { return !modified[i].Before(at) && nameOf(&files[i]) == name }); f != nil {
				claimed[filepath.Clean(f.path)] = true
				continue
			}
		}
		ambiguous++
		for i := range files {
			if bornTo(files[i]) == peer.PID {
				claimed[filepath.Clean(files[i].path)] = true
			}
		}
	}
	own, channel := piChannel(current.PID, birth)
	named := func(f *piSessionFile) bool { return !channel || nameOf(f) == own }
	var launched *piSessionFile
	explicit := ""
	session, sessionID := launch.Session, launch.SessionID
	if session == "" && sessionID == "" {
		sessionID = reported
	}
	if session != "" || sessionID != "" {
		if selected, ok := matchPiSelection(files, session, sessionID, dir, cwd); ok {
			launched = &selected
		} else if sessionID != "" && validPiSessionID(sessionID) {
			explicit = sessionID
		} else {
			return none, errors.New("终端 Pi 指定的会话无法确认，未切换")
		}
	} else {
		for i := range files {
			if bornTo(files[i]) == current.PID {
				launched = &files[i]
			}
		}
	}
	recent := newest(func(i int) bool { return !modified[i].Before(birth) && named(&files[i]) })
	switch {
	case recent != nil && ambiguous == 0:
		// Pi appends only to the session it holds, and every peer's is accounted for.
		return piTerminalIdentity{id: recent.ID, file: recent.path}, nil
	case launched != nil && named(launched):
		return piTerminalIdentity{id: launched.ID, file: launched.path}, nil
	case explicit != "":
		return piTerminalIdentity{id: explicit, explicitID: true}, nil
	case recent != nil:
		return piTerminalIdentity{id: recent.ID, file: recent.path}, nil
	}
	if launch.Continue || channel && own != "" {
		// Nothing written since launch: a continue launch still holds the session newest at
		// birth, and a published name holds the newest session of that name.
		if f := newest(func(i int) bool { return named(&files[i]) }); f != nil {
			return piTerminalIdentity{id: f.ID, file: f.path}, nil
		}
	}
	if launch.Resume || launch.Fork != "" {
		return none, errors.New("终端 Pi 尚未在所选会话中写入内容，无法确认所选会话，未切换")
	}
	// Pi writes a session file at the first user message; none since launch means none exists.
	return piTerminalIdentity{fresh: true}, nil
}

// piChannelName is the session name a live Pi publishes through the nodeprobe
// lifecycle extension; ok only for a fresh record this very process wrote.
func piChannelName(pid int, birth time.Time) (string, bool) {
	dir := os.Getenv("NODEPROBE_PI_ACTIVITY_DIR")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", false
		}
		dir = filepath.Join(home, ".local", "state", "nodeprobe", "pi-activity")
	}
	data, err := os.ReadFile(filepath.Join(dir, strconv.Itoa(pid)+".json"))
	if err != nil {
		return "", false
	}
	var record struct {
		Schema   int     `json:"schema_version"`
		Provider string  `json:"provider"`
		PID      int     `json:"pid"`
		Name     *string `json:"session_name"`
		Updated  int64   `json:"updated_at_ms"`
	}
	if json.Unmarshal(data, &record) != nil || record.Schema != 2 || record.Provider != "pi" || record.PID != pid {
		return "", false
	}
	// The extension heartbeats every second; older is stale, and before birth is a previous PID owner.
	at := time.UnixMilli(record.Updated)
	if age := time.Since(at); at.Before(birth) || age > 5*time.Second || age < -time.Second {
		return "", false
	}
	if record.Name == nil {
		return "", true
	}
	return piSessionName(*record.Name), true
}

// matchPiSelection resolves a launch's session selection (path, exact or unique partial ID) or explicit session ID.
func matchPiSelection(files []piSessionFile, session, sessionID, dir, cwd string) (piSessionFile, bool) {
	if sessionID != "" {
		for _, f := range files {
			if f.ID == sessionID {
				return f, true
			}
		}
		return piSessionFile{}, false
	}
	if session == "" {
		return piSessionFile{}, false
	}
	if strings.ContainsRune(session, '/') || strings.HasSuffix(session, ".jsonl") {
		path := session
		if !filepath.IsAbs(path) {
			path = filepath.Join(cwd, path)
		}
		path = filepath.Clean(path)
		for _, f := range files {
			if filepath.Clean(f.path) == path {
				return f, true
			}
		}
		return piSessionFile{}, false
	}
	var found []piSessionFile
	for _, f := range files {
		if f.ID == session {
			return f, true
		}
		if strings.HasPrefix(f.ID, session) {
			found = append(found, f)
		}
	}
	if len(found) == 1 {
		return found[0], true
	}
	return piSessionFile{}, false
}

// validPiSessionID follows Pi's documented ID charset: letters, digits, '.', '_', '-',
// starting and ending with a letter or digit.
func validPiSessionID(id string) bool {
	if id == "" || len(id) > 128 {
		return false
	}
	alnum := func(r byte) bool { return r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' }
	for i := 0; i < len(id); i++ {
		if c := id[i]; !alnum(c) && c != '.' && c != '_' && c != '-' {
			return false
		}
	}
	return alnum(id[0]) && alnum(id[len(id)-1])
}
