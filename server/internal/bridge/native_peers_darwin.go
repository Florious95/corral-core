//go:build darwin

package bridge

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/unix"

	"github.com/agentmirror/agentmirror/internal/spawnmeter"
)

func piProcessCandidates(ctx context.Context, self int) ([]PiPeer, error) {
	procs, err := unix.SysctlKinfoProcSlice("kern.proc.all")
	if err != nil {
		return nil, errors.New("process table unavailable")
	}
	var peers []PiPeer
	for _, proc := range procs {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		pid := int(proc.Proc.P_pid)
		switch unix.ByteSliceToString(proc.Proc.P_comm[:]) {
		case "node", "bun", "pi":
		default:
			continue
		}
		if pid <= 1 || pid == self {
			continue
		}
		args, err := processArguments(pid)
		if err != nil {
			continue // another user's process, or exited
		}
		if kept, pi := piPeerArgs(args); pi {
			peers = append(peers, PiPeer{PID: pid, Args: kept})
		}
	}
	return peers, nil
}

// lsof is the only stable darwin interface for another process's cwd.
func processWorkingDirs(ctx context.Context, peers []PiPeer) (map[int]string, error) {
	pids := make([]string, len(peers))
	for i, peer := range peers {
		pids[i] = strconv.Itoa(peer.PID)
	}
	probe, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	done := spawnmeter.Begin(probe, spawnmeter.NativeProbe)
	out, err := exec.CommandContext(probe, "lsof", "-a", "-d", "cwd", "-Fn", "-p", strings.Join(pids, ",")).Output()
	done(err)
	if probe.Err() != nil || (err != nil && len(out) == 0) {
		return nil, errors.New("process working directories unavailable")
	}
	dirs := map[int]string{}
	pid := 0
	scan := bufio.NewScanner(bytes.NewReader(out))
	for scan.Scan() {
		line := scan.Text()
		switch {
		case strings.HasPrefix(line, "p"):
			pid, _ = strconv.Atoi(line[1:])
		case strings.HasPrefix(line, "n") && pid > 0:
			dirs[pid] = line[1:]
		}
	}
	return dirs, nil
}

func processBirth(pid int) (time.Time, error) {
	info, err := unix.SysctlKinfoProcSlice("kern.proc.pid", pid)
	if err != nil {
		return time.Time{}, err
	}
	if len(info) != 1 || int(info[0].Proc.P_pid) != pid {
		return time.Time{}, unix.ESRCH
	}
	stamp := info[0].Proc.P_starttime
	return time.Unix(stamp.Sec, int64(stamp.Usec)*1000), nil
}
