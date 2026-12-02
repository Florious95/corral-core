package api

import (
	"log/slog"
	"os"
)

func serverDefaults(opts Options) (*slog.Logger, bool, int, string) {
	log := opts.Log
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}

	filterAgents := opts.Nodeprobe != nil
	port := opts.ListenPort
	if port <= 0 {
		port = 9900
	}
	hostName := opts.HostName
	if hostName == "" {
		hostName, _ = os.Hostname()
	}
	if hostName == "" {
		hostName = "agentmirror"
	}
	return log, filterAgents, port, hostName
}
