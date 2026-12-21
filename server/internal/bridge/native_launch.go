package bridge

// Pi rewrites its own process title, which erases its argv. When a mode switch
// hands a native command to a surviving shell, the pane's start command is that
// shell, so the replacement's mode and session would be unknowable. The daemon
// records the exact command it handed over, first bound to "the next Pi born in
// this pane after the hand-off", then pinned to that process's birth.
// @contract
// @pre written only by ReplaceNativeAgent, before the command reaches the pane
// @post an erased foreground Pi launched by the daemon has its real argv back
// @err a record for another root, an older birth or another pinned process proves nothing
// @inv argv stays in a host-private pane option; never logged or sent to a client

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"slices"
	"strings"
	"time"
)

const nativeLaunchOption = "@corral_native_launch"

type nativeLaunch struct {
	Args    []string `json:"args"`
	Root    int      `json:"root"`
	After   int64    `json:"after"` // unix ns just before the hand-off
	PID     int      `json:"pid,omitempty"`
	Started string   `json:"started,omitempty"`
}

func encodeNativeLaunch(l nativeLaunch) string {
	data, _ := json.Marshal(l)
	return base64.StdEncoding.EncodeToString(data)
}

func decodeNativeLaunch(value string) (nativeLaunch, bool) {
	var l nativeLaunch
	value = strings.TrimSpace(value)
	if value == "" || len(value) > 256<<10 {
		return l, false
	}
	data, err := base64.StdEncoding.DecodeString(value)
	if err != nil || json.Unmarshal(data, &l) != nil || len(l.Args) == 0 || l.Root <= 1 {
		return nativeLaunch{}, false
	}
	return l, true
}

// launchedArguments returns the recorded command for the process it launched.
func launchedArguments(record string, pid, root int) ([]string, bool) {
	l, ok := decodeNativeLaunch(record)
	if !ok || l.Root != root {
		return nil, false
	}
	if l.PID != 0 {
		stamp, err := processStamp(pid)
		return l.Args, err == nil && l.PID == pid && l.Started == stamp
	}
	// Unbound, the record speaks only for a Pi born within the hand-off's startup window.
	birth, err := processBirth(pid)
	handoff := time.Unix(0, l.After)
	return l.Args, err == nil && !birth.Before(handoff) && birth.Before(handoff.Add(nativeLaunchWindow))
}

const nativeLaunchWindow = time.Minute

func (p *Pane) rememberNativeLaunch(ctx context.Context, root int, args []string) error {
	value := encodeNativeLaunch(nativeLaunch{Args: args, Root: root, After: time.Now().UnixNano()})
	_, err := runTmux(ctx, p.socket, p.timeout, "set-option", "-p", "-t", p.target, nativeLaunchOption, value)
	return err
}

// BindNativeLaunch pins an unbound record to the process it started, so a later
// Pi typed into the same shell can no longer claim the daemon's command.
func (p *Pane) BindNativeLaunch(ctx context.Context, process NativeProcess) error {
	out, err := runTmux(ctx, p.socket, p.timeout, "display-message", "-p", "-t", p.target, "#{"+nativeLaunchOption+"}")
	if err != nil {
		return err
	}
	l, ok := decodeNativeLaunch(string(out))
	if !ok || l.PID != 0 || l.Root != process.RootPID || !slices.Equal(l.Args, process.Args) {
		return nil
	}
	l.PID, l.Started = process.PID, process.Started
	_, err = runTmux(ctx, p.socket, p.timeout, "set-option", "-p", "-t", p.target, nativeLaunchOption, encodeNativeLaunch(l))
	return err
}
