package bridge

// A Pi launch is carried over as written. Only what a mode switch is about
// changes: the mode, and the session the daemon resumes. The prompts the launch
// fed are dropped (RPC mode rejects @file arguments; the way back would replay
// them). Every other word stays verbatim and in order, whether or not this
// daemon knows the option. Pi's own argv grammar is mirrored only to tell an
// option's value from a prompt.
// @contract
// @pre argv of one verified native Pi process
// @post PiLaunch separates session selection, initial prompts and the untouched rest
// @err only a launch that does not hold a pane (print, export, help...) is refused
// @inv argv stays host-private; only mode and session selection are ever added

import (
	"errors"
	"path/filepath"
	"strings"
)

// Pi options that take the next word, whatever it is (pi-coding-agent cli/args.js).
var piValueOptions = map[string]bool{
	"--provider": true, "--model": true, "--api-key": true, "--system-prompt": true, "--append-system-prompt": true,
	"--name": true, "-n": true, "--session": true, "--session-id": true, "--fork": true, "--session-dir": true,
	"--models": true, "--tools": true, "-t": true, "--exclude-tools": true, "-xt": true, "--thinking": true,
	"--extension": true, "-e": true, "--skill": true, "--prompt-template": true, "--theme": true,
}

// Pi options that take the next word unless it is an option.
var piOptionalValues = map[string]bool{"--mode": true, "--use-theme": true, "--tui-mode": true}

// Pi options that never take a value.
var piFlagOptions = map[string]bool{
	"-c": true, "--continue": true, "-r": true, "--resume": true, "--no-session": true,
	"-nbt": true, "--no-builtin-tools": true, "-nt": true, "--no-tools": true, "-ne": true, "--no-extensions": true,
	"--no-mcp": true, "-ns": true, "--no-skills": true, "-np": true, "--no-prompt-templates": true, "--no-themes": true,
	"-nc": true, "--no-context-files": true, "--verbose": true, "-a": true, "--approve": true, "-na": true,
	"--no-approve": true, "--offline": true,
}

// Options that make Pi exit instead of holding a pane.
var piOneShotOptions = map[string]bool{"-p": true, "--print": true, "--export": true, "--list-models": true, "-h": true, "--help": true, "-v": true, "--version": true}

// PiLaunch is one native Pi argv split by meaning.
type PiLaunch struct {
	Prefix    []string // executable, plus the script for node/bun
	Options   []string // the rest of the launch, verbatim and in order
	Session   string   // --session <path|id>
	SessionID string   // --session-id <id>
	Fork      string   // --fork <path|id>
	Continue  bool
	Resume    bool
	NoSession bool
}

// ParsePiLaunch splits argv; erased argv (Pi's own process title) has no options.
func ParsePiLaunch(args []string) (PiLaunch, error) {
	var l PiLaunch
	if _, _, ok := piArguments(args); !ok {
		return l, errors.New("not a native Pi launch")
	}
	start := 1
	if base := filepath.Base(args[0]); base == "node" || base == "bun" {
		start = 2
	}
	l.Prefix = append([]string(nil), args[:start]...)
	for i := start; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			break // only prompts follow
		}
		if arg == "" || arg[0] == '@' || arg[0] != '-' {
			continue // an initial prompt or @file (or a word Pi's process title erased)
		}
		if piOneShotOptions[arg] {
			return l, errors.New("Pi launch is not interactive")
		}
		next, value := "", i+1 < len(args)
		if value {
			next = args[i+1]
		}
		switch {
		case piValueOptions[arg]:
		case piOptionalValues[arg]:
			value = value && !strings.HasPrefix(next, "-")
		case !piFlagOptions[arg] && strings.HasPrefix(arg, "--") && !strings.Contains(arg, "="):
			// An unknown option takes a value the way Pi does: a word that is neither option nor @file.
			value = value && !strings.HasPrefix(next, "-") && !strings.HasPrefix(next, "@")
		default:
			value = false
		}
		if value {
			i++
		} else {
			next = ""
		}
		name, inline, _ := strings.Cut(arg, "=")
		switch {
		case arg == "-c" || arg == "--continue":
			l.Continue = true
		case arg == "-r" || arg == "--resume":
			l.Resume = true
		case arg == "--no-session":
			l.NoSession = true
		case name == "--mode":
		case name == "--session":
			l.Session = inline + next
		case name == "--session-id":
			l.SessionID = inline + next
		case name == "--fork":
			l.Fork = inline + next
		case value:
			l.Options = append(l.Options, arg, next)
		default:
			l.Options = append(l.Options, arg)
		}
	}
	return l, nil
}

// PiCommand is the launch with only its mode and session selection changed
// (no selection starts a new session). They go right after the program, so no
// option of the launch can take them as its value. It never adds a
// daemon/private executable.
func PiCommand(process PiProcess, mode string, selection ...string) ([]string, error) {
	l, err := ParsePiLaunch(process.Args)
	if err != nil {
		return nil, err
	}
	args := append([]string(nil), l.Prefix...)
	if mode == "rpc" {
		args = append(args, "--mode", "rpc")
	}
	return append(append(args, selection...), l.Options...), nil
}
