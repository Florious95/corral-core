//go:build linux

package bridge

import (
	"os"
	"strconv"
)

// Executable symlink only; process environment/auth are never opened.
func commandExecutable(pid int) (string, error) {
	return os.Readlink("/proc/" + strconv.Itoa(pid) + "/exe")
}
