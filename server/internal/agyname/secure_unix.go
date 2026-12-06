//go:build unix

package agyname

import (
	"errors"
	"os"

	"golang.org/x/sys/unix"
)

// openOwned validates both sides of open, rejects symlinks and never blocks on
// a FIFO/device. Watch descriptors use O_EVTONLY on Darwin.
func openOwned(path string, directory, watch bool) (*os.File, error) {
	before, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	flags := unix.O_RDONLY | unix.O_NONBLOCK | unix.O_CLOEXEC | unix.O_NOFOLLOW
	if watch {
		flags = eventOpenFlags()
	}
	fd, err := unix.Open(path, flags, 0)
	if err != nil {
		return nil, err
	}
	file := os.NewFile(uintptr(fd), path)
	after, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, err
	}
	var stat unix.Stat_t
	statErr := unix.Fstat(fd, &stat)
	validType := after.Mode().IsRegular()
	if directory {
		validType = after.IsDir()
	}
	if statErr != nil || stat.Uid != uint32(os.Getuid()) || !validType ||
		!os.SameFile(before, after) || before.Mode()&os.ModeSymlink != 0 {
		file.Close()
		return nil, errors.New("untrusted agy path")
	}
	return file, nil
}
