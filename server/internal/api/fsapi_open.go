package api

import (
	"errors"
	"os"
	"strings"

	"golang.org/x/sys/unix"
)

var (
	fsErrSymlink      = errors.New("symlink denied")
	fsErrNotDirectory = errors.New("not a directory")
	fsErrNotFile      = errors.New("not a file")
)

// fsOpenNoFollow descends from an os.Root fd without ever resolving an intermediate link.
// @contract
// @pre name is a validated relative path, or the internal root name "."
// @post the returned fd owns the opened object; callers close it
// @err symlinks fail closed, including a directory swapped after an earlier check
// @inv no absolute pathname opens, no EvalSymlinks, no check-then-open containment gap
func fsOpenNoFollow(root *os.Root, name string, directory bool) (*os.File, error) {
	current, err := root.OpenFile(".", os.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	if name == "." {
		return current, nil
	}
	parts := strings.Split(name, "/")
	for i, part := range parts {
		next, err := fsOpenChild(current, part, i < len(parts)-1 || directory)
		_ = current.Close()
		if err != nil {
			return nil, err
		}
		current = next
	}
	return current, nil
}

func fsOpenChild(parent *os.File, name string, directory bool) (*os.File, error) {
	flags := unix.O_RDONLY | unix.O_NOFOLLOW | unix.O_NONBLOCK | unix.O_CLOEXEC
	if directory {
		flags |= unix.O_DIRECTORY
	}
	fd, err := unix.Openat(int(parent.Fd()), name, flags, 0)
	if err == nil {
		return os.NewFile(uintptr(fd), name), nil
	}
	if errors.Is(err, unix.ELOOP) {
		return nil, fsErrSymlink
	}
	// Some kernels report ENOTDIR rather than ELOOP for NOFOLLOW|DIRECTORY.
	// Metadata is still relative to the already-owned parent, never a mutable pathname.
	var info unix.Stat_t
	statErr := unix.Fstatat(int(parent.Fd()), name, &info, unix.AT_SYMLINK_NOFOLLOW)
	if statErr == nil {
		kind := info.Mode & unix.S_IFMT
		switch {
		case kind == unix.S_IFLNK:
			return nil, fsErrSymlink
		case directory && kind != unix.S_IFDIR:
			return nil, fsErrNotDirectory
		case !directory && kind != unix.S_IFREG:
			return nil, fsErrNotFile
		}
	} else if errors.Is(statErr, unix.ENOENT) {
		return nil, statErr
	}
	return nil, err
}

// fsEntryAt reads only the entry's own metadata, so listing cannot follow a raced link either.
func fsEntryAt(parent *os.File, name string) (fsEntry, error) {
	var info unix.Stat_t
	if err := unix.Fstatat(int(parent.Fd()), name, &info, unix.AT_SYMLINK_NOFOLLOW); err != nil {
		return fsEntry{}, err
	}
	entry := fsEntry{Name: name, Type: "other", MtimeMS: info.Mtim.Sec*1000 + info.Mtim.Nsec/1_000_000}
	switch info.Mode & unix.S_IFMT {
	case unix.S_IFDIR:
		entry.Type = "dir"
	case unix.S_IFREG:
		entry.Type, entry.Size, entry.Preview = "file", info.Size, fsPreview(name)
	case unix.S_IFLNK:
		// Intentionally omit target/size/preview: v1.1 never resolves a link, even for metadata.
		entry.Type = "symlink"
	}
	return entry, nil
}
