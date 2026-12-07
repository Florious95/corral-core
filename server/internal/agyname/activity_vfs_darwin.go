//go:build darwin

package agyname

import (
	"errors"
	"fmt"
	"sync"
	"unsafe"

	"modernc.org/libc"
	sqlite "modernc.org/sqlite/lib"
)

const activityVFS = "corral-agy-readonly"

type vfsOpenFunc func(*libc.TLS, uintptr, uintptr, uintptr, int32, uintptr) int32

var (
	// A separate named VFS; SQLite's global default and system calls are unchanged.
	agyUnixVFS          uintptr
	agyUnixOpen         vfsOpenFunc
	agyReadVFS          sqlite.Tsqlite3_vfs
	registerActivityVFS = sync.OnceValue(initActivityVFS)
)

// The Unix shm handler honors readonly_shm=1. The WAL handler, unlike shm,
// still requests READWRITE|CREATE on a read-only DB. Strip both atomically at
// xOpen, not by an Lstat check or a write-open followed by a fallback.
func openActivityFile(tls *libc.TLS, _, name, file uintptr, flags int32, out uintptr) int32 {
	if name == 0 || flags&(sqlite.SQLITE_OPEN_MAIN_DB|sqlite.SQLITE_OPEN_WAL) == 0 {
		return sqlite.SQLITE_CANTOPEN
	}
	flags = flags&^(sqlite.SQLITE_OPEN_READWRITE|sqlite.SQLITE_OPEN_CREATE) | sqlite.SQLITE_OPEN_READONLY | sqlite.SQLITE_OPEN_NOFOLLOW
	return agyUnixOpen(tls, agyUnixVFS, name, file, flags, out)
}

func denyActivityDelete(*libc.TLS, uintptr, uintptr, int32) int32 { return sqlite.SQLITE_READONLY }

// modernc v1.61.0's generated __ccgo_fp represents callback values with
// this funcval ABI. Keep callbacks non-closures and this struct process-live.
// The native-writer and race gates must be rerun on any driver upgrade.
func ccgoFunc(f any) uintptr { return (*[2]uintptr)(unsafe.Pointer(&f))[1] }

func initActivityVFS() error {
	tls := libc.NewTLS()
	defer tls.Close()
	name, err := libc.CString("unix")
	if err != nil {
		return err
	}
	defer libc.Xfree(tls, name)
	agyUnixVFS = sqlite.Xsqlite3_vfs_find(tls, name)
	if agyUnixVFS == 0 {
		return errors.New("Unix SQLite VFS unavailable")
	}
	agyReadVFS = *(*sqlite.Tsqlite3_vfs)(unsafe.Pointer(agyUnixVFS))
	if agyReadVFS.FiVersion != 3 || agyReadVFS.FxOpen == 0 {
		return errors.New("unexpected Unix SQLite VFS ABI")
	}
	agyUnixOpen = *(*vfsOpenFunc)(unsafe.Pointer(&agyReadVFS.FxOpen))
	agyReadVFS.FzName, err = libc.CString(activityVFS)
	if err != nil {
		return err
	}
	agyReadVFS.FpNext = 0
	agyReadVFS.FxOpen = ccgoFunc(openActivityFile)
	agyReadVFS.FxDelete = ccgoFunc(denyActivityDelete)
	if rc := sqlite.Xsqlite3_vfs_register(tls, uintptr(unsafe.Pointer(&agyReadVFS)), 0); rc != sqlite.SQLITE_OK {
		libc.Xfree(tls, agyReadVFS.FzName)
		return fmt.Errorf("register Antigravity SQLite VFS: %d", rc)
	}
	return nil
}
