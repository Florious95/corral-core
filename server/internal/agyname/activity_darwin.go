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

	_ "modernc.org/sqlite"
)

const summaryDB = "conversation_summaries.db"

var errSummaryChanged = errors.New("Antigravity summary identity changed during read")

type summaryInode struct {
	dev int32
	ino uint64
}

// Missing sidecars are a no-open idle case only for an already confirmed
// binding. Other missing/invalid identities, and changes after opening, are
// faults. Lstat is an identity filter, not a substitute for the VFS flags.
func summaryIdentities(root string) (files [4]summaryInode, missing bool, err error) {
	base := filepath.Join(root, summaryDB)
	for i, path := range []string{root, base, base + "-wal", base + "-shm"} {
		info, err := os.Lstat(path)
		if i > 0 && errors.Is(err, os.ErrNotExist) {
			missing = true
			continue
		}
		if err != nil {
			return files, false, err
		}
		stat := info.Sys().(*syscall.Stat_t)
		if stat.Uid != uint32(os.Getuid()) || (i == 0 && !info.IsDir()) || (i > 0 && !info.Mode().IsRegular()) {
			return files, false, errors.New("untrusted Antigravity summary file")
		}
		files[i] = summaryInode{stat.Dev, stat.Ino}
	}
	return files, missing, nil
}

func readActivity(ctx context.Context, root string, ids []string) (map[string]string, error) {
	before, missing, err := summaryIdentities(root)
	if missing || err != nil {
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
	if missing || before != after {
		return nil, errSummaryChanged
	}
	return values, nil
}

func queryActivity(ctx context.Context, path string, ids []string) (values map[string]string, err error) {
	options := url.Values{
		"vfs": {activityVFS}, "mode": {"ro"}, "readonly_shm": {"1"},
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
