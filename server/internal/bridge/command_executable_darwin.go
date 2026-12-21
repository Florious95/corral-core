//go:build darwin

package bridge

import (
	"bytes"
	"errors"
	"golang.org/x/sys/unix"
)

// Kernel executable prefix only; environment/trailing argv bytes are never decoded or exported.
func commandExecutable(pid int) (string, error) {
	data, err := unix.SysctlRaw("kern.procargs2", pid)
	if err != nil || len(data) < 5 {
		return "", errors.New("executable_unavailable")
	}
	end := bytes.IndexByte(data[4:], 0)
	if end < 1 {
		return "", errors.New("executable_unavailable")
	}
	return string(data[4 : 4+end]), nil
}
