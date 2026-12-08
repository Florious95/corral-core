//go:build darwin

package agyname

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func openSummaryWAL(t *testing.T, root string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(root, summaryDB))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	db.SetMaxOpenConns(1)
	for _, stmt := range []string{
		"PRAGMA journal_mode=WAL",
		"CREATE TABLE conversation_summaries(conversation_id TEXT PRIMARY KEY,status TEXT,not_fully_idle NUMERIC,killed NUMERIC)",
	} {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatal(err)
		}
	}
	return db
}

func TestSummaryReadsCommittedWALAndDoesNotCreateSidecars(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	ids := []string{testUUID, secondUUID}
	if got, err := readActivity(ctx, root, ids); got != nil || err != nil {
		t.Fatalf("missing database = %v, %v", got, err)
	}
	db := openSummaryWAL(t, root)
	if _, err := db.Exec("INSERT INTO conversation_summaries VALUES (?, 'CASCADE_RUN_STATUS_RUNNING',1,0)", testUUID); err != nil {
		t.Fatal(err)
	}
	got, err := readActivity(ctx, root, ids)
	if err != nil || got[testUUID] != "working" || len(got) != 1 {
		t.Fatalf("live WAL = %v, %v", got, err)
	}
	if _, err := db.Exec("UPDATE conversation_summaries SET killed=1 WHERE conversation_id=?", testUUID); err != nil {
		t.Fatal(err)
	}
	got, err = readActivity(ctx, root, ids)
	if err != nil || got[testUUID] != "unknown" {
		t.Fatalf("killed row = %v, %v", got, err)
	}
	if _, err := db.Exec("UPDATE conversation_summaries SET status='CASCADE_RUN_STATUS_IDLE',not_fully_idle=0,killed=0 WHERE conversation_id=?", testUUID); err != nil {
		t.Fatal(err)
	}
	got, err = readActivity(ctx, root, ids)
	if err != nil || got[testUUID] != "idle" {
		t.Fatalf("idle row = %v, %v", got, err)
	}
	for i := range 105 {
		id := fmt.Sprintf("00000000-0000-4000-a000-%012d", i)
		if _, err := db.Exec("INSERT INTO conversation_summaries VALUES (?, 'CASCADE_RUN_STATUS_RUNNING',1,0)", id); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	got, err = readActivity(ctx, root, ids)
	if err != nil || len(got) != len(ids)-1 || got[ids[len(ids)-1]] != "working" || got[testUUID] != "idle" {
		t.Fatalf("multi-chunk WAL = %d rows, last=%q first=%q, %v", len(got), got[ids[len(ids)-1]], got[testUUID], err)
	}
	var busy, logPages, checkpointed int
	if err := db.QueryRow("PRAGMA wal_checkpoint(TRUNCATE)").Scan(&busy, &logPages, &checkpointed); err != nil || busy != 0 || logPages != 0 || checkpointed != 0 {
		t.Fatalf("checkpoint = (%d,%d,%d), %v", busy, logPages, checkpointed, err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	assertSummaryReadDoesNotCreateSidecars(t, ctx, root, ids)
}

func assertSummaryReadDoesNotCreateSidecars(t *testing.T, ctx context.Context, root string, ids []string) {
	t.Helper()
	path := filepath.Join(root, summaryDB)
	assertAbsent := func() {
		t.Helper()
		for _, suffix := range []string{"-wal", "-shm"} {
			if _, err := os.Lstat(path + suffix); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("%s unexpectedly exists: %v", suffix, err)
			}
		}
	}
	assertAbsent()
	if got, err := readActivity(ctx, root, ids); got != nil || err != nil {
		t.Fatalf("missing sidecars = %v, %v", got, err)
	}
	// Bypass the Lstat filter to exercise the actual zero-create VFS path when
	// the last writer closes immediately after that filter accepted the files.
	if _, err := queryActivity(ctx, path, ids); err == nil {
		t.Fatal("read unexpectedly succeeded without sidecars")
	}
	assertAbsent()
}

func TestSummaryFlagsDoNotCoerceUnknownValues(t *testing.T) {
	for _, tc := range []struct {
		status, nonIdle, killed any
	}{
		{"CASCADE_RUN_STATUS_RUNNING", int64(0), int64(0)},
		{"CASCADE_RUN_STATUS_IDLE", int64(1), int64(1)},
		{"CASCADE_RUN_STATUS_RUNNING", int64(1), int64(1)},
		{"CASCADE_RUN_STATUS_IDLE", int64(2), int64(0)},
		{"CASCADE_RUN_STATUS_RUNNING", int64(1), nil},
		{"CASCADE_RUN_STATUS_IDLE", int64(0), nil},
		{"CASCADE_RUN_STATUS_IDLE", "0", int64(0)},
		{"future", int64(1), int64(0)},
		{[]byte("CASCADE_RUN_STATUS_IDLE"), int64(0), int64(0)},
	} {
		if got := decodeActivity(tc.status, tc.nonIdle, tc.killed); got != "unknown" {
			t.Errorf("%+v = %q", tc, got)
		}
	}
}

func TestSummaryDecodesToolWaitAsWorking(t *testing.T) {
	for _, tc := range []struct {
		status  string
		nonIdle int64
		want    string
	}{
		{"CASCADE_RUN_STATUS_RUNNING", 1, "working"},
		{"CASCADE_RUN_STATUS_IDLE", 1, "working"},
		{"CASCADE_RUN_STATUS_IDLE", 0, "idle"},
	} {
		if got := decodeActivity(tc.status, tc.nonIdle, int64(0)); got != tc.want {
			t.Errorf("(%s,%d,0) = %q, want %q", tc.status, tc.nonIdle, got, tc.want)
		}
	}
}

func TestSummaryToolWaitSequenceReadsThroughWAL(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	db := openSummaryWAL(t, root)
	ids := []string{testUUID, secondUUID}
	for _, tc := range []struct {
		status  string
		nonIdle int64
		want    string
	}{
		{"CASCADE_RUN_STATUS_RUNNING", 1, "working"},
		{"CASCADE_RUN_STATUS_IDLE", 1, "working"},
		{"CASCADE_RUN_STATUS_IDLE", 0, "idle"},
	} {
		if _, err := db.Exec("INSERT OR REPLACE INTO conversation_summaries VALUES (?, ?, ?, 0)", testUUID, tc.status, tc.nonIdle); err != nil {
			t.Fatal(err)
		}
		got, err := readActivity(ctx, root, ids)
		if err != nil || len(got) != 1 || got[testUUID] != tc.want {
			t.Errorf("committed WAL (%s,%d,0) = %v, %v; want %q", tc.status, tc.nonIdle, got, err, tc.want)
		}
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	assertSummaryReadDoesNotCreateSidecars(t, ctx, root, ids)
}
