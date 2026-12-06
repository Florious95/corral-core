//go:build darwin

package agyname

import (
	"errors"
	"runtime"
	"unsafe"

	"golang.org/x/sys/unix"
)

type nativeProcSource struct{}

func (nativeProcSource) processes() ([]process, error) {
	table, err := unix.SysctlKinfoProcSlice("kern.proc.all")
	if err != nil {
		return nil, err
	}
	out := make([]process, 0, len(table))
	for _, p := range table {
		out = append(out, process{
			key:    procKey{int(p.Proc.P_pid), p.Proc.P_starttime.Sec, int64(p.Proc.P_starttime.Usec)},
			parent: int(p.Eproc.Ppid), group: int(p.Eproc.Pgid), foreground: int(p.Eproc.Tpgid),
			tty: p.Eproc.Tdev, comm: unix.ByteSliceToString(p.Proc.P_comm[:]),
		})
	}
	return out, nil
}

// Fixed public libproc layouts from sys/proc_info.h (both Darwin 64-bit ABIs).
type bsdInfo struct {
	Prefix              [12]uint32
	Comm                [16]byte
	Name                [32]byte
	Rest                [6]uint32
	StartSec, StartUsec uint64
}

func sameIncarnation(key procKey) bool {
	var b bsdInfo
	return pidInfo(key.pid, 3, 0, unsafe.Pointer(&b), unsafe.Sizeof(b)) == int(unsafe.Sizeof(b)) &&
		int64(b.StartSec) == key.sec && int64(b.StartUsec) == key.usec
}

func (nativeProcSource) files(key procKey) ([]string, error) {
	if !sameIncarnation(key) {
		return nil, errors.New("process incarnation changed")
	}
	size := pidInfo(key.pid, 1, 0, nil, 0)
	if size <= 0 || size > 1<<20 {
		return nil, errors.New("invalid fd table")
	}
	type fdInfo struct {
		FD   int32
		Kind uint32
	}
	fds := make([]fdInfo, size/8+128)
	n := pidInfo(key.pid, 1, 0, unsafe.Pointer(&fds[0]), uintptr(len(fds)*8))
	if n <= 0 || n >= len(fds)*8 || n%8 != 0 {
		return nil, errors.New("incomplete fd table")
	}
	var paths []string
	for _, fd := range fds[:n/8] {
		if fd.Kind != 1 { // PROX_FDTYPE_VNODE
			continue
		}
		// proc_fileinfo(24) + vnode_info(152) + MAXPATHLEN(1024).
		var vnode [1200]byte
		if pidFDInfo(key.pid, int(fd.FD), unsafe.Pointer(&vnode[0]), uintptr(len(vnode))) == len(vnode) {
			paths = append(paths, unix.ByteSliceToString(vnode[176:]))
		}
	}
	runtime.KeepAlive(fds)
	if !sameIncarnation(key) {
		return nil, errors.New("process changed during fd scan")
	}
	return paths, nil
}

func eventOpenFlags() int { return unix.O_EVTONLY | unix.O_CLOEXEC | unix.O_NOFOLLOW }
