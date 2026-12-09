//go:build darwin

package agyname

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"golang.org/x/sys/unix"
	_ "modernc.org/sqlite"
)

const summaryDB = "conversation_summaries.db"
const summarySidecarsMissing = 1<<2 | 1<<3

var errSummaryChanged = errors.New("Antigravity summary identity changed during read")

type summaryInode struct {
	dev int32
	ino uint64
}

// Missing files set the bit of their index; a missing or untrusted root is
// an error. Lstat is an identity filter, not a substitute for the VFS flags.
func summaryIdentities(root string) (files [4]summaryInode, missing uint8, err error) {
	base := filepath.Join(root, summaryDB)
	for i, path := range []string{root, base, base + "-wal", base + "-shm"} {
		info, err := os.Lstat(path)
		if i > 0 && errors.Is(err, syscall.ENOENT) {
			missing |= 1 << i
			continue
		}
		if err != nil {
			return files, 0, err
		}
		stat := info.Sys().(*syscall.Stat_t)
		if stat.Uid != uint32(os.Getuid()) || (i == 0 && !info.IsDir()) || (i > 0 && !info.Mode().IsRegular()) {
			return files, 0, errors.New("untrusted Antigravity summary file")
		}
		files[i] = summaryInode{stat.Dev, stat.Ino}
	}
	return files, missing, nil
}

func readActivity(ctx context.Context, root string, ids []string) (map[string]string, error) {
	before, missing, err := summaryIdentities(root)
	if missing != 0 || err != nil {
		if err == nil && missing == summarySidecarsMissing {
			return readMainOnlyActivity(ctx, root, ids)
		}
		return nil, err
	}
	if err := registerActivityVFS(); err != nil {
		return nil, err
	}
	values, err := queryActivity(ctx, filepath.Join(root, summaryDB), ids)
	if err != nil {
		return nil, err
	}
	after, missing, err := summaryIdentities(root)
	if err != nil {
		return nil, err
	}
	if missing != 0 || before != after {
		return nil, errSummaryChanged
	}
	return values, nil
}

func queryActivity(ctx context.Context, path string, ids []string) (map[string]string, error) {
	return queryActivityWithOption(ctx, path, ids, "readonly_shm")
}

func queryActivityWithOption(ctx context.Context, path string, ids []string, option string) (values map[string]string, err error) {
	options := url.Values{
		"vfs": {activityVFS}, "mode": {"ro"}, option: {"1"},
		"_pragma": {"query_only(ON)", "busy_timeout(0)", "cache_size(-128)", "temp_store(MEMORY)", "trusted_schema(OFF)"},
	}
	dsn := url.URL{Scheme: "file", Path: path, RawQuery: options.Encode()}
	db, err := sql.Open("sqlite", dsn.String())
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, db.Close()) }()
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(0)
	conn, err := db.Conn(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, conn.Close()) }()

	// Close each statement before stepping the next batch. They share only
	// this call's connection and deadline; no WAL snapshot spans statements.
	values = make(map[string]string, len(ids))
	for batch := range slices.Chunk(ids, 100) {
		if err := readActivityRows(ctx, conn, batch, values); err != nil {
			return nil, err
		}
	}
	return values, ctx.Err()
}

var mainOnlyAfterPrecheck, mainOnlyAfterQuery func()

func readMainOnlyActivity(ctx context.Context, root string, ids []string) (map[string]string, error) {
	rootFD, err := unix.Open(root, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, errors.Join(errSummaryChanged, err)
	}
	defer unix.Close(rootFD)
	dbFD, err := unix.Openat(rootFD, summaryDB, unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, errors.Join(errSummaryChanged, err)
	}
	defer unix.Close(dbFD)
	var dir, db unix.Stat_t
	uid := uint32(os.Getuid())
	if unix.Fstat(rootFD, &dir) != nil || unix.Fstat(dbFD, &db) != nil || dir.Uid != uid || db.Uid != uid ||
		dir.Mode&unix.S_IFMT != unix.S_IFDIR || db.Mode&unix.S_IFMT != unix.S_IFREG {
		return nil, errSummaryChanged
	}
	kq, err := unix.Kqueue()
	if err != nil {
		return nil, errors.Join(errSummaryChanged, err)
	}
	defer unix.Close(kq)
	unix.CloseOnExec(kq)
	// Arm before the pre-check: matching boundary identities alone miss ABA.
	watches := []unix.Kevent_t{
		{Ident: uint64(rootFD), Filter: unix.EVFILT_VNODE, Flags: unix.EV_ADD | unix.EV_CLEAR, Fflags: unix.NOTE_WRITE | unix.NOTE_DELETE | unix.NOTE_RENAME | unix.NOTE_REVOKE},
		{Ident: uint64(dbFD), Filter: unix.EVFILT_VNODE, Flags: unix.EV_ADD | unix.EV_CLEAR, Fflags: unix.NOTE_WRITE | unix.NOTE_EXTEND | unix.NOTE_ATTRIB | unix.NOTE_DELETE | unix.NOTE_RENAME | unix.NOTE_REVOKE | unix.NOTE_LINK},
	}
	if _, err := unix.Kevent(kq, watches, nil, nil); err != nil {
		return nil, errors.Join(errSummaryChanged, err)
	}
	check := func() bool {
		files, missing, err := summaryIdentities(root)
		if err != nil || missing != summarySidecarsMissing ||
			files[0] != (summaryInode{dir.Dev, dir.Ino}) || files[1] != (summaryInode{db.Dev, db.Ino}) {
			return false
		}
		var header [2]byte
		n, err := unix.Pread(dbFD, header[:], 18)
		return err == nil && n == len(header) && header == [2]byte{2, 2}
	}
	if !check() {
		return nil, errSummaryChanged
	}
	if mainOnlyAfterPrecheck != nil {
		mainOnlyAfterPrecheck()
	}
	if err := registerActivityVFS(); err != nil {
		return nil, errors.Join(errSummaryChanged, err)
	}
	values, err := queryActivityWithOption(ctx, filepath.Join(root, summaryDB), ids, "immutable")
	if err != nil {
		return nil, errors.Join(errSummaryChanged, err)
	}
	if mainOnlyAfterQuery != nil {
		mainOnlyAfterQuery()
	}
	if !check() {
		return nil, errSummaryChanged
	}
	var pending [1]unix.Kevent_t
	if n, err := unix.Kevent(kq, nil, pending[:], &unix.Timespec{}); err != nil || n != 0 || ctx.Err() != nil {
		return nil, errors.Join(errSummaryChanged, err, ctx.Err())
	}
	return values, nil
}

func readActivityRows(ctx context.Context, conn *sql.Conn, ids []string, values map[string]string) (err error) {
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	rows, err := conn.QueryContext(ctx, `SELECT conversation_id,status,not_fully_idle,killed FROM conversation_summaries WHERE conversation_id IN (`+strings.Repeat("?,", len(ids)-1)+"?)", args...)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	for rows.Next() {
		var id string
		var status, nonIdle, killed any
		if err := rows.Scan(&id, &status, &nonIdle, &killed); err != nil {
			return err
		}
		if _, duplicate := values[id]; duplicate || !slices.Contains(ids, id) {
			return errors.New("ambiguous Antigravity summary rows")
		}
		values[id] = decodeActivity(status, nonIdle, killed)
	}
	return errors.Join(rows.Err(), ctx.Err())
}

func decodeActivity(status, nonIdle, killed any) string {
	if killed == int64(0) {
		switch {
		case nonIdle == int64(1) && (status == "CASCADE_RUN_STATUS_RUNNING" || status == "CASCADE_RUN_STATUS_IDLE"):
			return "working"
		case status == "CASCADE_RUN_STATUS_IDLE" && nonIdle == int64(0):
			return "idle"
		}
	}
	return "unknown"
}
