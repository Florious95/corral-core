//go:build linux

package bridge

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

func piProcessCandidates(ctx context.Context, self int) ([]PiPeer, error) {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil, errors.New("process table unavailable")
	}
	var peers []PiPeer
	for _, entry := range entries {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		pid, err := strconv.Atoi(entry.Name())
		if err != nil || pid <= 1 || pid == self {
			continue
		}
		comm, err := os.ReadFile(fmt.Sprintf("/proc/%d/comm", pid))
		if err != nil {
			continue
		}
		switch strings.TrimSpace(string(comm)) {
		case "node", "bun", "pi", "pi-rpc":
		default:
			continue
		}
		args, err := processArguments(pid)
		if err != nil {
			continue
		}
		if kept, pi := piPeerArgs(args); pi {
			peers = append(peers, PiPeer{PID: pid, Args: kept})
		}
	}
	return peers, nil
}

func processWorkingDirs(_ context.Context, peers []PiPeer) (map[int]string, error) {
	dirs := map[int]string{}
	for _, peer := range peers {
		if dir, err := os.Readlink(fmt.Sprintf("/proc/%d/cwd", peer.PID)); err == nil {
			dirs[peer.PID] = dir
		}
	}
	return dirs, nil
}

func processBirth(pid int) (time.Time, error) {
	stamp, err := processStamp(pid)
	if err != nil {
		return time.Time{}, err
	}
	ticks, err := strconv.ParseInt(stamp, 10, 64)
	if err != nil {
		return time.Time{}, err
	}
	data, err := os.ReadFile("/proc/stat")
	if err != nil {
		return time.Time{}, err
	}
	for _, line := range strings.Split(string(data), "\n") {
		if boot, ok := strings.CutPrefix(line, "btime "); ok {
			seconds, err := strconv.ParseInt(strings.TrimSpace(boot), 10, 64)
			if err != nil {
				return time.Time{}, err
			}
			const clockTicks = 100 // USER_HZ on every supported Linux ABI
			return time.Unix(seconds, 0).Add(time.Duration(ticks) * time.Second / clockTicks), nil
		}
	}
	return time.Time{}, errors.New("boot time unavailable")
}
