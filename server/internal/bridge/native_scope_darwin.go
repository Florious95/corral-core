//go:build darwin

package bridge

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"golang.org/x/sys/unix"
)

// @inv Only current root/foreground-group metadata and bounded ancestors are read.
// No host-wide argv or process-table probe is used for a verified cache hit.
func nativeScope(ctx context.Context, root int, tty string) (string, []nativeScopeProcess, error) {
	rootInfo, err := unix.SysctlKinfoProcSlice("kern.proc.pid", root)
	if err != nil || len(rootInfo) != 1 {
		return "", nil, errors.New("native root metadata unavailable")
	}
	r := rootInfo[0]
	var device unix.Stat_t
	if err := unix.Stat(tty, &device); err != nil || r.Eproc.Tdev != device.Rdev || r.Eproc.Tpgid <= 1 {
		return "", nil, errors.New("native foreground tty unavailable")
	}
	group := int(r.Eproc.Tpgid)
	members, err := unix.SysctlKinfoProcSlice("kern.proc.pgrp", group)
	if err != nil || len(members) == 0 || len(members) > 256 {
		return "", nil, errors.New("native foreground group unavailable or oversized")
	}
	metadata := make(map[int]unix.KinfoProc, len(members)+1)
	metadata[root] = r
	for _, member := range members {
		metadata[int(member.Proc.P_pid)] = member
	}
	if len(metadata) > 256 {
		return "", nil, errors.New("native scope exceeds structural budget")
	}
	var rows []nativeScopeProcess
	for _, member := range members {
		if ctx.Err() != nil {
			return "", nil, ctx.Err()
		}
		if int(member.Eproc.Pgid) != group || int(member.Eproc.Tpgid) != group || member.Eproc.Tdev != device.Rdev {
			return "", nil, errors.New("native foreground binding changed")
		}
		pid, ancestor := int(member.Proc.P_pid), int(member.Proc.P_pid)
		for steps := 0; ancestor > 1 && ancestor != root && steps < 256; steps++ {
			if ctx.Err() != nil {
				return "", nil, ctx.Err()
			}
			current, ok := metadata[ancestor]
			if !ok {
				if len(metadata) >= 256 {
					return "", nil, errors.New("native scope exceeds structural budget")
				}
				info, err := unix.SysctlKinfoProcSlice("kern.proc.pid", ancestor)
				if err != nil || len(info) != 1 {
					return "", nil, errors.New("native ancestry unavailable")
				}
				current = info[0]
				metadata[ancestor] = current
			}
			parent := int(current.Eproc.Ppid)
			if parent == ancestor {
				return "", nil, errors.New("native ancestry is cyclic")
			}
			ancestor = parent
		}
		if ancestor == root {
			stamp := member.Proc.P_starttime
			rows = append(rows, nativeScopeProcess{pid: pid, group: group, birth: fmt.Sprintf("%d.%06d", stamp.Sec, stamp.Usec)})
		}
	}
	stamp := r.Proc.P_starttime
	return fmt.Sprintf("%d.%06d", stamp.Sec, stamp.Usec), rows, nil
}

// ForegroundGroup reads the kernel's view of root's terminal foreground process
// group: whether a member runs one of commands (kernel command names), and a
// fingerprint of root and every member (pid, start, command). tmux's
// pane_current_command names only the group's leader, which is the wrapper when
// a non-interactive shell or launcher runs the agent without exec.
// Two sysctls, no exec, no argv. An unreadable group is ("", false).
func ForegroundGroup(root int, commands map[string]bool) (agent bool, fingerprint string) {
	if root <= 1 {
		return false, ""
	}
	info, err := unix.SysctlKinfoProcSlice("kern.proc.pid", root)
	if err != nil || len(info) != 1 || info[0].Eproc.Tpgid <= 1 {
		return false, ""
	}
	members, err := unix.SysctlKinfoProcSlice("kern.proc.pgrp", int(info[0].Eproc.Tpgid))
	if err != nil {
		return false, ""
	}
	start := info[0].Proc.P_starttime
	rows := make([]string, 0, len(members))
	for _, member := range members {
		if member.Eproc.Tdev != info[0].Eproc.Tdev {
			continue
		}
		command := unix.ByteSliceToString(member.Proc.P_comm[:])
		agent = agent || commands[command]
		at := member.Proc.P_starttime
		rows = append(rows, fmt.Sprintf("%d.%d.%06d:%s", member.Proc.P_pid, at.Sec, at.Usec, command))
	}
	sort.Strings(rows)
	return agent, fmt.Sprintf("%d.%d.%06d/%d ", root, start.Sec, start.Usec, info[0].Eproc.Tpgid) + strings.Join(rows, " ")
}
