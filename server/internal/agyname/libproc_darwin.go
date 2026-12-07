//go:build darwin

package agyname

import (
	"syscall"
	"unsafe"
)

// Same libSystem trampoline ABI used by x/sys/unix; no cgo or subprocess.
//
//go:linkname libprocCall6 syscall.syscall6
func libprocCall6(fn, a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, syscall.Errno)

var procPIDInfoAddr, procPIDFDInfoAddr uintptr

//go:cgo_import_dynamic libc_proc_pidinfo proc_pidinfo "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic libc_proc_pidfdinfo proc_pidfdinfo "/usr/lib/libSystem.B.dylib"

func pidInfo(pid, flavor int, arg uint64, buffer unsafe.Pointer, size uintptr) int {
	n, _, _ := libprocCall6(procPIDInfoAddr, uintptr(pid), uintptr(flavor), uintptr(arg), uintptr(buffer), size, 0)
	return int(int32(n))
}

func pidFDInfo(pid, fd int, buffer unsafe.Pointer, size uintptr) int {
	n, _, _ := libprocCall6(procPIDFDInfoAddr, uintptr(pid), uintptr(fd), 2, uintptr(buffer), size, 0)
	return int(int32(n))
}
