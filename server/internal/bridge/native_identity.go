package bridge

import (
	"context"
	"crypto/sha256"
	"errors"
	"path/filepath"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
)

// nativePaneDescriptor is scoped live input. Launch text is host-private and
// never retained in a cache, log, or protocol object.
// @inv descriptor reuse never authorizes mutation or bypasses NativeAgent.
type nativeScopeProcess struct {
	pid, group int
	birth      string
}

// NativeIdentity contains only verified identity and private fingerprints.
// @inv Args/launch text/Session are never retained; this hint cannot authorize I/O.
type NativeIdentity struct {
	process           NativeProcess
	rootBirth, socket string
	structure         string
	device, inode     uint64
	fingerprint       [32]byte
}

func (i *NativeIdentity) Process() NativeProcess { return i.process }

type nativePaneDescriptor struct {
	root        int
	tty, socket string
	structure   string
	launch      *string
	launched    string // nativeLaunchOption: the daemon's own replacement command, base64 JSON
}

func (p *Pane) nativeDescriptor(ctx context.Context, withLaunch bool) (nativePaneDescriptor, error) {
	var d nativePaneDescriptor
	format := "#{pane_pid}|#{pane_tty}|#{pane_dead}"
	if withLaunch {
		format += "|#{socket_path}|#{pane_current_command}|#{pane_current_path}|#{session_id}|#{" + nativeLaunchOption + "}|#{pane_start_command}"
	}
	out, err := runTmux(ctx, p.socket, p.timeout, "display-message", "-p", "-t", p.target, format)
	if err != nil {
		return d, err
	}
	fields := 3
	if withLaunch {
		fields = 9
	}
	parts := strings.SplitN(strings.TrimSpace(string(out)), "|", fields)
	if len(parts) != fields || parts[2] != "0" {
		return d, errors.New("native agent pane is not live")
	}
	d.root, err = strconv.Atoi(parts[0])
	if err != nil || d.root <= 1 {
		return nativePaneDescriptor{}, errors.New("native agent root unavailable")
	}
	d.tty = parts[1]
	if withLaunch {
		d.socket, d.structure = parts[3], strings.Join(parts[4:7], "\x00")
		d.launched, d.launch = parts[7], &parts[8]
	}
	return d, nil
}

// NativeIdentityHint validates every hit with current scoped tmux and kernel
// evidence. Full misses reuse that descriptor and kernel scope; mutation
// callers use NativeAgent.
// @post hit means equivalent unique foreground identity, never merely a live PID.
// @post a full miss with readable kernel scope starts no ps process.
// @err unsupported/unreadable kernel scope falls back to the complete probe.
func (p *Pane) NativeIdentityHint(ctx context.Context, previous *NativeIdentity) (*NativeIdentity, bool, error) {
	d, err := p.nativeDescriptor(ctx, true)
	if err != nil {
		return nil, false, err
	}
	if ctx.Err() != nil {
		return nil, false, ctx.Err()
	}
	socket, socketErr := filepath.EvalSymlinks(d.socket)
	var file unix.Stat_t
	if socketErr == nil {
		socket, socketErr = filepath.Abs(socket)
	}
	if socketErr == nil {
		socketErr = unix.Stat(socket, &file)
	}
	rootBirth, rows, scopeErr := nativeScope(ctx, d.root, d.tty)
	if ctx.Err() != nil {
		return nil, false, ctx.Err()
	}
	if previous != nil && socketErr == nil && scopeErr == nil && previous.socket == socket && previous.device == uint64(file.Dev) && previous.inode == uint64(file.Ino) && previous.structure == d.structure && previous.rootBirth == rootBirth && previous.process.RootPID == d.root && previous.process.TTY == d.tty {
		var current NativeProcess
		var fingerprint [32]byte
		valid := true
		for _, row := range rows {
			if ctx.Err() != nil {
				return nil, false, ctx.Err()
			}
			args, err := p.nativeArguments(ctx, row.pid, d)
			if err != nil {
				valid = false // inability to inspect cannot prove uniqueness
				break
			}
			provider, mode, _, supported := agentArguments(args)
			if !supported {
				continue
			}
			if current.PID != 0 {
				valid = false
				break
			}
			if mode == "interactive" {
				mode = "tui"
			}
			birth, err := processStamp(row.pid)
			if err != nil || birth != row.birth {
				valid = false
				break
			}
			current = NativeProcess{PID: row.pid, RootPID: d.root, Group: row.group, TTY: d.tty, Mode: mode, Provider: provider, Started: birth}
			fingerprint = sha256.Sum256([]byte(strings.Join(args, "\x00")))
		}
		birth, latest, err := nativeScope(ctx, d.root, d.tty)
		if valid && err == nil && birth == rootBirth && sameNativeScope(rows, latest) && ctx.Err() == nil && current.PID == previous.process.PID && current.Started == previous.process.Started && current.Group == previous.process.Group && current.Mode == previous.process.Mode && current.Provider == previous.process.Provider && fingerprint == previous.fingerprint {
			return previous, true, nil
		}
	}
	var process NativeProcess
	if scopeErr == nil {
		process, err = p.nativeAgentFromScope(ctx, d, rows)
	} else {
		// Transient foreground transitions only: returning an error here would
		// retire a live registered bridge, so the complete probe stays.
		process, err = p.nativeAgentFromDescriptor(ctx, d)
	}
	if err != nil || ctx.Err() != nil {
		if ctx.Err() != nil {
			err = ctx.Err()
		}
		return nil, false, err
	}
	// A correct full result remains usable even when low-cost guard is unavailable,
	// but cannot enter the cache without complete birth/socket evidence.
	finalBirth, finalRows, finalErr := nativeScope(ctx, d.root, d.tty)
	if ctx.Err() != nil {
		return nil, false, ctx.Err()
	}
	if socketErr != nil || scopeErr != nil || rootBirth == "" || finalErr != nil || finalBirth != rootBirth || !sameNativeScope(rows, finalRows) {
		process.Args, process.Session = nil, ""
		return &NativeIdentity{process: process}, false, nil
	}
	fingerprint := sha256.Sum256([]byte(strings.Join(process.Args, "\x00")))
	process.Args, process.Session = nil, ""
	return &NativeIdentity{process: process, rootBirth: rootBirth, socket: socket, structure: d.structure, device: uint64(file.Dev), inode: uint64(file.Ino), fingerprint: fingerprint}, false, nil
}

// nativeAgentFromScope is nativeAgentFromDescriptor over kernel scope rows
// (foreground group on the pane tty, rooted at the pane): the same unique
// supported-agent and mode decision, without a ps process. Each argv is bound
// to its row by an unchanged birth stamp, so a reused PID is never attributed.
// @inv display hint only; NativeAgent remains the fresh proof for any I/O.
func (p *Pane) nativeAgentFromScope(ctx context.Context, d nativePaneDescriptor, rows []nativeScopeProcess) (NativeProcess, error) {
	var found NativeProcess
	for _, row := range rows {
		if ctx.Err() != nil {
			return NativeProcess{}, ctx.Err()
		}
		args, err := p.nativeArguments(ctx, row.pid, d)
		if err != nil {
			if errors.Is(err, ErrTmuxTimeout) {
				return NativeProcess{}, err
			}
			continue
		}
		provider, mode, session, ok := agentArguments(args)
		if !ok {
			continue
		}
		if found.PID != 0 {
			return NativeProcess{}, ErrAmbiguousNativeAgent
		}
		if mode == "interactive" {
			mode = "tui"
		}
		if birth, err := processStamp(row.pid); err != nil || birth != row.birth {
			continue
		}
		found = NativeProcess{PID: row.pid, RootPID: d.root, Group: row.group, TTY: d.tty, Mode: mode, Session: session, Args: args, Provider: provider, Started: row.birth}
	}
	if found.PID == 0 {
		return found, ErrNoNativeAgent
	}
	return found, nil
}

func sameNativeScope(before, after []nativeScopeProcess) bool {
	if len(before) != len(after) {
		return false
	}
	seen := make(map[int]nativeScopeProcess, len(before))
	for _, row := range before {
		seen[row.pid] = row
	}
	for _, row := range after {
		if old, ok := seen[row.pid]; !ok || old != row {
			return false
		}
	}
	return true
}

func (i *NativeIdentity) Cacheable() bool { return i != nil && i.rootBirth != "" && i.socket != "" }

// nativeArguments is shared by full probing and hit guards, including the
// authoritative literal launch proof for a foreground Pi with erased argv.
func (p *Pane) nativeArguments(ctx context.Context, pid int, d nativePaneDescriptor) ([]string, error) {
	args, err := processArguments(pid)
	if err != nil {
		return nil, err
	}
	if len(args) == 0 || (args[0] != "pi" && args[0] != "pi-rpc") {
		return args, nil
	}
	for _, arg := range args[1:] {
		if arg != "" {
			return args, nil
		}
	}
	var command, launched string
	if d.launch != nil {
		command, launched = *d.launch, d.launched
	} else {
		out, err := runTmux(ctx, p.socket, p.timeout, "display-message", "-p", "-t", p.target, "#{"+nativeLaunchOption+"}|#{pane_start_command}")
		if err != nil {
			return nil, err
		}
		launched, command, _ = strings.Cut(strings.TrimSpace(string(out)), "|")
	}
	// A command the daemon itself handed to this pane's shell is the launch proof
	// a shell-rooted pane cannot give (its start command is the shell).
	if recorded, ok := launchedArguments(launched, pid, d.root); ok {
		if provider, _, _, known := agentArguments(recorded); known && provider == "pi" {
			return recorded, nil
		}
	}
	title := args[0]
	args, err = nativeStartArguments(command)
	if err != nil {
		// Run by a launcher's shell script (Team Agent seats): that script is the launch.
		if kind, script, scriptErr := agentLauncher(pid, d.root, command, "pi"); scriptErr == nil && kind == launchedScript {
			return script.args, nil
		}
		// Typed into the pane's shell: the pane launch is that shell, and Pi's own
		// process title erased its argv. Only the bare interactive launch is then
		// known, and only while the runtime is the interpreter the title replaced.
		if executable, execErr := commandExecutable(pid); execErr == nil && title == "pi" && erasedPiRuntime(executable) {
			return []string{"pi"}, nil
		}
		return nil, err
	}
	if provider, _, _, _ := agentArguments(args); provider != "pi" {
		return nil, errors.New("erased Pi argv cannot prove another provider")
	}
	return args, nil
}

func erasedPiRuntime(executable string) bool {
	base := filepath.Base(executable)
	return base == "node" || base == "bun"
}
