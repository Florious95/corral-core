//go:build linux

package bridge

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
)

type linuxNativeMetadata struct {
	pid, parent, group, foreground int
	tty                            uint32
	birth                          string
}

func readLinuxNativeMetadata(pid int) (linuxNativeMetadata, error) {
	var row linuxNativeMetadata
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return row, err
	}
	at := strings.LastIndexByte(string(data), ')')
	if at < 0 {
		return row, errors.New("invalid native structural metadata")
	}
	fields := strings.Fields(string(data[at+1:]))
	if len(fields) < 20 || fields[0] == "Z" {
		return row, errors.New("native structural metadata unavailable")
	}
	row.pid = pid
	values := []*int{&row.parent, &row.group, &row.foreground}
	for i, index := range []int{1, 2, 5} {
		*values[i], err = strconv.Atoi(fields[index])
		if err != nil {
			return linuxNativeMetadata{}, err
		}
	}
	device, err := strconv.ParseInt(fields[4], 10, 64)
	if err != nil {
		return linuxNativeMetadata{}, err
	}
	row.tty, row.birth = uint32(device), fields[19]
	return row, nil
}

// @inv Traverse only the pane-root subtree, at most 256 structural nodes.
func nativeScope(ctx context.Context, root int, tty string) (string, []nativeScopeProcess, error) {
	r, err := readLinuxNativeMetadata(root)
	if err != nil {
		return "", nil, err
	}
	var device unix.Stat_t
	if err := unix.Stat(tty, &device); err != nil || r.foreground <= 1 {
		return "", nil, errors.New("native foreground tty unavailable")
	}
	major, minor := unix.Major(device.Rdev), unix.Minor(device.Rdev)
	encoded := uint32((minor & 0xff) | ((major & 0xfff) << 8) | ((minor & 0xfff00) << 12))
	if encoded != r.tty {
		return "", nil, errors.New("native root tty changed")
	}
	pending := []int{root}
	seen := make(map[int]bool)
	var rows []nativeScopeProcess
	for len(pending) != 0 {
		if ctx.Err() != nil {
			return "", nil, ctx.Err()
		}
		pid := pending[0]
		pending = pending[1:]
		if seen[pid] || len(seen) >= 256 {
			return "", nil, errors.New("native subtree cyclic or oversized")
		}
		seen[pid] = true
		row, err := readLinuxNativeMetadata(pid)
		if err != nil {
			return "", nil, err
		}
		if row.group == r.foreground && row.foreground == r.foreground && row.tty == encoded {
			rows = append(rows, nativeScopeProcess{pid: pid, group: row.group, birth: row.birth})
		}
		// A child can be forked by a non-main thread; inspect every bounded task,
		// not just /task/<pid>/children, or uniqueness would be unproven.
		tasks, err := os.ReadDir(fmt.Sprintf("/proc/%d/task", pid))
		if err != nil || len(tasks) > 256 {
			return "", nil, errors.New("native task scope unavailable or oversized")
		}
		for _, task := range tasks {
			if ctx.Err() != nil {
				return "", nil, ctx.Err()
			}
			data, err := os.ReadFile(fmt.Sprintf("/proc/%d/task/%s/children", pid, task.Name()))
			if err != nil {
				return "", nil, err
			}
			for _, child := range strings.Fields(string(data)) {
				id, err := strconv.Atoi(child)
				if err != nil || id <= 1 || len(pending)+len(seen) >= 256 {
					return "", nil, errors.New("native subtree child unavailable or oversized")
				}
				childInfo, err := readLinuxNativeMetadata(id)
				if err != nil || childInfo.parent != pid {
					return "", nil, errors.New("native subtree changed")
				}
				pending = append(pending, id)
			}
		}
	}
	return r.birth, rows, nil
}

// ForegroundGroup reports whether a process in root's subtree, in its terminal's
// foreground process group, runs one of commands (kernel command names), and a
// fingerprint of root and those members (pid, start, command). tmux's
// pane_current_command names only the group's leader, which is the wrapper when
// a non-interactive shell or launcher runs the agent without exec. No argv.
func ForegroundGroup(root int, commands map[string]bool) (agent bool, fingerprint string) {
	if root <= 1 {
		return false, ""
	}
	r, err := readLinuxNativeMetadata(root)
	if err != nil || r.foreground <= 1 {
		return false, ""
	}
	var rows []string
	pending, seen := []int{root}, 0
	for len(pending) != 0 && seen < 256 {
		pid := pending[0]
		pending, seen = pending[1:], seen+1
		data, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
		if err != nil {
			continue
		}
		open, end := strings.IndexByte(string(data), '('), strings.LastIndexByte(string(data), ')')
		row, err := readLinuxNativeMetadata(pid)
		if err == nil && open >= 0 && end > open && row.group == r.foreground && row.tty == r.tty {
			command := string(data[open+1 : end])
			agent = agent || commands[command]
			rows = append(rows, fmt.Sprintf("%d.%s:%s", pid, row.birth, command))
		}
		children, _ := os.ReadFile(fmt.Sprintf("/proc/%d/task/%d/children", pid, pid))
		for _, child := range strings.Fields(string(children)) {
			if id, err := strconv.Atoi(child); err == nil && id > 1 {
				pending = append(pending, id)
			}
		}
	}
	sort.Strings(rows)
	return agent, fmt.Sprintf("%d.%s/%d ", root, r.birth, r.foreground) + strings.Join(rows, " ")
}
