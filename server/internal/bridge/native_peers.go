package bridge

// Pi keeps no external record of which session a terminal UI holds. Before a
// terminal Pi is converted from session-store evidence, the daemon must know
// whether another live Pi shares the working directory and could own that
// evidence. This runs only for an explicit user conversion, never on a cadence.
// @contract
// @pre one explicit conversion request; cwd is the verified pane's working directory
// @post every other live Pi process whose cwd is cwd, with its argv (empty when erased)
// @err an unreadable process table fails the whole query; callers must refuse, not guess
// @inv argv stays in memory and is never logged or exported; no process is signalled

import (
	"context"
	"path/filepath"
	"time"
)

// PiPeer is another live native Pi process in the same working directory.
type PiPeer struct {
	PID  int
	Args []string // nil when Pi's process title erased its argv
}

// PiPeers lists live Pi processes other than self whose working directory is cwd.
func PiPeers(ctx context.Context, cwd string, self int) ([]PiPeer, error) {
	want, err := filepath.EvalSymlinks(cwd)
	if err != nil {
		return nil, err
	}
	candidates, err := piProcessCandidates(ctx, self)
	if err != nil || len(candidates) == 0 {
		return nil, err
	}
	dirs, err := processWorkingDirs(ctx, candidates)
	if err != nil {
		return nil, err
	}
	var peers []PiPeer
	for _, peer := range candidates {
		dir, ok := dirs[peer.PID]
		if !ok {
			continue // exited between the scan and the cwd read
		}
		if resolved, err := filepath.EvalSymlinks(dir); err == nil && filepath.Clean(resolved) == filepath.Clean(want) {
			peers = append(peers, peer)
		}
	}
	return peers, nil
}

// piPeerArgs classifies one candidate's argv: Pi with options, erased Pi, or not Pi.
func piPeerArgs(args []string) (kept []string, pi bool) {
	if _, _, ok := piArguments(args); ok {
		for _, arg := range args[1:] {
			if arg != "" {
				return args, true
			}
		}
		return nil, true
	}
	if len(args) > 0 && (args[0] == "pi" || args[0] == "pi-rpc") {
		for _, arg := range args[1:] {
			if arg != "" {
				return nil, false
			}
		}
		return nil, true
	}
	return nil, false
}

// ProcessBirth is the wall-clock start of a live process.
func ProcessBirth(pid int) (time.Time, error) { return processBirth(pid) }
