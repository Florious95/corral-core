package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/agentmirror/agentmirror/internal/guirpc"
)

const notGUIWorker = -1

func dispatchGUIWorker(args []string) int {
	// gui-worker runs inside a pane created by conversation_create; it is not a
	// daemon instance and never touches the daemon's pidfile, token or ports.
	if (len(args) == 3 || len(args) == 4) && args[0] == "gui-worker" {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
		defer stop()
		sessionID := ""
		if len(args) == 4 {
			sessionID = args[3]
		}
		if err := guirpc.RunSession(ctx, args[1], args[2], sessionID); err != nil && !errors.Is(err, context.Canceled) {
			fmt.Fprintln(os.Stderr, "structured agent stopped:", err)
			return 1
		}
		return 0
	}
	return notGUIWorker
}
