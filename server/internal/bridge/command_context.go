package bridge

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/agentmirror/agentmirror/internal/spawnmeter"
)

// CommandContext is host-private. It cannot authorize native input or process replacement.
type CommandContext struct {
	Process                                    NativeProcess
	CWD, Home, PackageRoot, Version, RuntimeID string
	UID                                        uint32
}

// CommandMetadataContext shares the foreground/birth guards without broadening NativeAgent I/O.
// @contract
// @pre a catalog-authorized pane; bounded context deadline
// @post exact foreground CLI/context or unknown; private argv/paths stay on the host
// @err ambiguous/replaced/unsupported identity fails closed
// @inv no env/auth/config/Agent invocation, PTY writes, adoption, mode changes, or mutations
func (p *Pane) CommandMetadataContext(ctx context.Context) (CommandContext, error) {
	// Metadata needs the current foreground scope/cwd, not a shell launch or resume argv.
	// Never read pane_start_command here; NativeAgent keeps its independent I/O proof.
	out, err := runTmux(ctx, p.socket, p.timeout, "display-message", "-p", "-t", p.target,
		"#{pane_pid}|#{pane_tty}|#{pane_dead}|#{pane_current_path}")
	parts := strings.SplitN(strings.TrimSpace(string(out)), "|", 4)
	if err != nil || len(parts) != 4 || parts[2] != "0" {
		return CommandContext{}, errors.New("context_unavailable")
	}
	root, err := strconv.Atoi(parts[0])
	if err != nil || root <= 1 {
		return CommandContext{}, errors.New("context_unavailable")
	}
	d := nativePaneDescriptor{root: root, tty: parts[1]}
	birth, rows, err := nativeScope(ctx, d.root, d.tty)
	if err != nil {
		return CommandContext{}, errors.New("context_unavailable")
	}
	cwd, err := filepath.EvalSymlinks(parts[3])
	if err != nil {
		return CommandContext{}, errors.New("cwd_unavailable")
	}
	var found CommandContext
	for _, row := range rows {
		if ctx.Err() != nil {
			return CommandContext{}, ctx.Err()
		}
		args, err := processArguments(row.pid)
		if err != nil {
			return CommandContext{}, errors.New("identity_unavailable")
		}
		provider, mode, known := commandAgentArguments(args)
		executable, _ := commandExecutable(row.pid)
		root, version, installedProvider := commandPackageContext(ctx, []string{executable})
		if installedProvider == "" {
			root, version, installedProvider = commandPackageContext(ctx, args)
		}
		if installedProvider == "" && strings.Contains(filepath.ToSlash(executable), "/.local/share/claude/versions/") {
			installedProvider, version = "claude_code", filepath.Base(executable)
		}
		if !known {
			provider, mode = installedProvider, "tui"
			if provider != "claude_code" && provider != "codex" {
				continue
			}
		} else if installedProvider != "" && installedProvider != provider {
			return CommandContext{}, errors.New("identity_conflict")
		}
		if found.Process.PID != 0 {
			return CommandContext{}, errors.New("identity_ambiguous")
		}
		stamp, err := processStamp(row.pid)
		if err != nil || stamp != row.birth {
			return CommandContext{}, errors.New("identity_changed")
		}
		// User account ownership is kernel metadata, not the server's PATH/HOME or process env.
		done := spawnmeter.Begin(ctx, spawnmeter.NativeProbe)
		uidOut, err := exec.CommandContext(ctx, "/bin/ps", "-p", strconv.Itoa(row.pid), "-o", "uid=").Output()
		done(err)
		if err != nil {
			return CommandContext{}, errors.New("owner_unavailable")
		}
		uid := strings.TrimSpace(string(uidOut))
		ownerUID, err := strconv.ParseUint(uid, 10, 32)
		if err != nil {
			return CommandContext{}, errors.New("owner_unavailable")
		}
		account, err := user.LookupId(uid)
		if err != nil || account.HomeDir == "" {
			return CommandContext{}, errors.New("owner_unavailable")
		}
		if installedProvider == "claude_code" && root == "" && filepath.Dir(executable) != filepath.Join(account.HomeDir, ".local", "share", "claude", "versions") {
			return CommandContext{}, errors.New("installation_unverified")
		}
		for _, arg := range args {
			if arg == "--version" || arg == "--help" || arg == "-h" {
				return CommandContext{}, errors.New("not_interactive_context")
			}
			if provider == "codex" && arg == "app-server" {
				mode = "app-server"
			}
			if provider == "claude_code" && (arg == "--print" || arg == "-p") {
				mode = "native-sdk"
			}
		}
		if mode == "interactive" {
			mode = "tui"
		}
		identity := sha256.Sum256([]byte(p.socket + "\x00" + p.target + "\x00" + strconv.Itoa(row.pid) + "\x00" + stamp + "\x00" + provider + "\x00" + mode + "\x00" + cwd))
		found = CommandContext{Process: NativeProcess{PID: row.pid, RootPID: d.root, Group: row.group, TTY: d.tty, Started: stamp, Provider: provider, Mode: mode},
			CWD: cwd, Home: account.HomeDir, UID: uint32(ownerUID), PackageRoot: root, Version: version, RuntimeID: hex.EncodeToString(identity[:16])}
	}
	latestBirth, latestRows, err := nativeScope(ctx, d.root, d.tty)
	if found.Process.PID == 0 || err != nil || latestBirth != birth || !sameNativeScope(rows, latestRows) {
		return CommandContext{}, errors.New("identity_unknown_or_changed")
	}
	return found, nil
}

// commandAgentArguments classifies only scoped kernel metadata, never native I/O authority.
// @contract
// @pre args came from a current birth/tty/foreground/ancestry-checked PID
// @post exact Pi title erasure retains its mode; other argv use the existing CLI classifier
// @err unknown/ambiguous identity remains unavailable
// @inv no launch recovery, PATH guesses, retained argv, session or mutation capability
func commandAgentArguments(args []string) (provider, mode string, known bool) {
	if len(args) > 0 && args[0] == "pi-rpc" {
		for _, arg := range args[1:] {
			if arg != "" {
				return "", "", false
			}
		}
		return "pi", "rpc", true
	}
	provider, mode, _, known = agentArguments(args)
	return
}

// Only a provider-owned package manifest connected to a private launch path proves installation.
// Bare server PATH and model names are intentionally not consulted.
func commandPackage(args []string) (root, version, provider string) {
	return commandPackageContext(context.Background(), args)
}

func commandPackageContext(ctx context.Context, args []string) (root, version, provider string) {
	paths := args[:0]
	if len(args) > 0 {
		paths = args[:1]
	}
	if len(args) > 1 && (filepath.Base(args[0]) == "node" || filepath.Base(args[0]) == "bun") {
		paths = args[1:2]
	}
	for _, argument := range paths {
		if !filepath.IsAbs(argument) {
			continue
		}
		resolved, err := filepath.EvalSymlinks(argument)
		if err != nil {
			continue
		}
		path := filepath.Dir(resolved)
		for depth := 0; depth < 9; depth++ {
			manifest := filepath.Join(path, "package.json")
			info, err := os.Stat(manifest)
			if err == nil && info.Size() <= 64*1024 {
				data, err := ReadMetadataFile(ctx, manifest, path, 64*1024)
				var identity struct {
					Name    string `json:"name"`
					Version string `json:"version"`
				}
				if err == nil && json.Unmarshal(data, &identity) == nil {
					switch {
					case identity.Name == "@earendil-works/pi-coding-agent":
						provider = "pi"
					case identity.Name == "@xai-official/grok":
						provider = "grok"
					case identity.Name == "@anthropic-ai/claude-code" || strings.HasPrefix(identity.Name, "@anthropic-ai/claude-code-"):
						provider = "claude_code"
					case identity.Name == "@openai/codex" || strings.HasPrefix(identity.Name, "@openai/codex-"):
						provider = "codex"
					}
					if provider != "" {
						return path, identity.Version, provider
					}
				}
			}
			parent := filepath.Dir(path)
			if parent == path {
				break
			}
			path = parent
		}
	}
	return "", "", ""
}
