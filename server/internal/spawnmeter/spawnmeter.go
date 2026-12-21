// Package spawnmeter counts this daemon's own child-process creations by
// purpose (pid-churn.zero-spawn.v1 P0). It is the exact daemon-side counter
// that pid-churn.process-gate.v1 requires next to passive libproc sampling.
//
// It records only a purpose enum and an outcome. It never records argv,
// environment, user input, tokens or socket paths. It owns no goroutine or
// timer; consumers read Summary from an existing log line.
//
// @contract
// @pre every exec site in this module calls Begin exactly once per child it starts
// @post per-purpose started/ok/failed/timeout/canceled totals are monotonic
// @err none (counting never fails and never blocks)
// @inv no argv/env/input is retained; no allocation unless a summary is rendered
package spawnmeter

import (
	"context"
	"errors"
	"log/slog"
	"strconv"
	"strings"
	"sync/atomic"
)

// Purpose names why a child process was started.
type Purpose uint8

const (
	DiscoveryList Purpose = iota // discovery: one-shot tmux list-panes
	Nodeprobe                    // nodeprobe: accepted helper exec
	TmuxControl                  // tmuxctl: persistent control client start
	TmuxVersion                  // startup tmux -V gate
	BridgeTmux                   // bridge: one-shot tmux command
	BridgeControl                // bridge: wheel control client start
	NativeProbe                  // bridge: ps/lsof identity and metadata probes
	CursorTmux                   // cursorprovider: one-shot tmux or control client
	GUIRPCCommand                // guirpc: export/usage helper commands
	OverlayTmux                  // overlay: archived scratch client commands
	numPurposes
)

var purposeNames = [numPurposes]string{
	"discovery_list", "nodeprobe", "tmux_control", "tmux_version", "bridge_tmux",
	"bridge_control", "native_probe", "cursor_tmux", "guirpc_command", "overlay_tmux",
}

func (p Purpose) String() string {
	if p < numPurposes {
		return purposeNames[p]
	}
	return "unknown"
}

const (
	started = iota
	ok
	failed
	timeout
	canceled
	numFields
)

var counters [numPurposes][numFields]atomic.Uint64

// Begin records one child-process start and returns the recorder for its
// outcome. ctx (may be nil) disambiguates a deadline or cancellation that
// surfaced as a killed child. Call the recorder once; extra calls are ignored.
func Begin(ctx context.Context, p Purpose) func(error) {
	if p >= numPurposes {
		return func(error) {}
	}
	counters[p][started].Add(1)
	var once atomic.Bool
	return func(err error) {
		if !once.CompareAndSwap(false, true) {
			return
		}
		field := ok
		var cause error
		if ctx != nil {
			cause = ctx.Err()
		}
		switch {
		case err == nil:
		case errors.Is(cause, context.DeadlineExceeded) || errors.Is(err, context.DeadlineExceeded):
			field = timeout
		case errors.Is(cause, context.Canceled) || errors.Is(err, context.Canceled):
			field = canceled
		default:
			field = failed
		}
		counters[p][field].Add(1)
	}
}

// Counts is one purpose's totals.
type Counts struct{ Started, OK, Failed, Timeout, Canceled uint64 }

// Read returns the current totals for p.
func Read(p Purpose) Counts {
	if p >= numPurposes {
		return Counts{}
	}
	c := &counters[p]
	return Counts{c[started].Load(), c[ok].Load(), c[failed].Load(), c[timeout].Load(), c[canceled].Load()}
}

// Total is the number of children started for every purpose.
func Total() uint64 {
	var n uint64
	for p := Purpose(0); p < numPurposes; p++ {
		n += counters[p][started].Load()
	}
	return n
}

// Summary is a slog.LogValuer: rendering (and its allocation) happens only
// when the enclosing record is actually emitted. Only non-zero purposes are
// listed, as purpose=started/ok/failed/timeout/canceled.
type Summary struct{}

func (Summary) LogValue() slog.Value {
	var b strings.Builder
	for p := Purpose(0); p < numPurposes; p++ {
		c := Read(p)
		if c.Started == 0 {
			continue
		}
		if b.Len() > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(p.String())
		b.WriteByte('=')
		for i, v := range []uint64{c.Started, c.OK, c.Failed, c.Timeout, c.Canceled} {
			if i > 0 {
				b.WriteByte('/')
			}
			b.WriteString(strconv.FormatUint(v, 10))
		}
	}
	if b.Len() == 0 {
		return slog.StringValue("none")
	}
	return slog.StringValue(b.String())
}
