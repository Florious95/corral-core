package bridge

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"
)

// ReadMetadataFile reads a bounded regular installation file without following leaf symlinks.
// @contract
// @pre host-private path and already-proven installation boundary, never client wire input
// @post bounded bytes or controlled error; special files cannot hold a scan slot
// @err cancellation, nonregular, boundary escape, oversized or unreadable metadata
// @inv NONBLOCK + NOFOLLOW; no waiting helper thread, execution, or raw-path error projection
func ReadMetadataFile(ctx context.Context, path, boundary string, limit int) ([]byte, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	root, err := filepath.EvalSymlinks(boundary)
	if err != nil {
		return nil, errors.New("metadata_boundary")
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return nil, errors.New("metadata_unavailable")
	}
	rel, err := filepath.Rel(root, resolved)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return nil, errors.New("metadata_boundary")
	}
	fd, err := unix.Open(path, unix.O_RDONLY|unix.O_NONBLOCK|unix.O_NOFOLLOW, 0)
	if err != nil {
		return nil, errors.New("metadata_unavailable")
	}
	file := os.NewFile(uintptr(fd), path)
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return nil, errors.New("metadata_file_type")
	}
	if info.Size() > int64(limit) {
		return nil, errors.New("metadata_limit")
	}
	var data []byte
	buffer := make([]byte, 4096)
	for {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		n, readErr := file.Read(buffer)
		if len(data)+n > limit {
			return nil, errors.New("metadata_limit")
		}
		data = append(data, buffer[:n]...)
		if readErr == io.EOF {
			return data, nil
		}
		if readErr != nil {
			return nil, errors.New("metadata_unavailable")
		}
	}
}
