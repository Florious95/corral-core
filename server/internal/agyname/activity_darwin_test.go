//go:build darwin

package agyname

import (
	"context"
	"database/sql"
	"encoding/binary"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func openSummary(t *testing.T, root, journalMode string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(root, summaryDB))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	db.SetMaxOpenConns(1)
	for _, stmt := range []string{
		"PRAGMA journal_mode=" + journalMode,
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
	db := openSummary(t, root, "WAL")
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
	want := map[string]string{testUUID: "idle"}
	for i := range 105 {
		id := fmt.Sprintf("00000000-0000-4000-a000-%012d", i)
		if _, err := db.Exec("INSERT INTO conversation_summaries VALUES (?, 'CASCADE_RUN_STATUS_RUNNING',1,0)", id); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
		want[id] = "working"
	}
	got, err = readActivity(ctx, root, ids)
	if err != nil || len(got) != len(ids)-1 || got[ids[len(ids)-1]] != "working" || got[testUUID] != "idle" {
		t.Fatalf("multi-chunk WAL = %d rows, last=%q first=%q, %v", len(got), got[ids[len(ids)-1]], got[testUUID], err)
	}
	checkpointAndCloseSummary(t, db)
	assertSummaryReadDoesNotCreateSidecars(t, ctx, root, ids, want)
}

func checkpointAndCloseSummary(t *testing.T, db *sql.DB) {
	t.Helper()
	var busy, logPages, checkpointed int
	if err := db.QueryRow("PRAGMA wal_checkpoint(TRUNCATE)").Scan(&busy, &logPages, &checkpointed); err != nil || busy != 0 || logPages != 0 || checkpointed != 0 {
		t.Fatalf("checkpoint = (%d,%d,%d), %v", busy, logPages, checkpointed, err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
}

func assertSummarySidecars(t *testing.T, path string, present ...string) {
	t.Helper()
	for _, suffix := range []string{"-wal", "-shm"} {
		_, err := os.Lstat(path + suffix)
		if slices.Contains(present, suffix) {
			if err != nil {
				t.Fatalf("fixture sidecar %s: %v", suffix, err)
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("%s must be absent: %v", suffix, err)
		}
	}
}

func assertSummaryReadDoesNotCreateSidecars(t *testing.T, ctx context.Context, root string, ids []string, want map[string]string) {
	t.Helper()
	path := filepath.Join(root, summaryDB)
	assertSummarySidecars(t, path)
	got, err := readActivity(ctx, root, ids)
	assertSummarySidecars(t, path)
	if err != nil || !maps.Equal(got, want) {
		t.Errorf("checkpointed main = %v, %v; want %v", got, err, want)
	}
	// Bypass the Lstat filter to exercise the actual zero-create VFS path when
	// the last writer closes immediately after that filter accepted the files.
	if _, err := queryActivity(ctx, path, ids); err == nil {
		t.Error("WAL-path read unexpectedly succeeded without sidecars")
	}
	assertSummarySidecars(t, path)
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
	db := openSummary(t, root, "WAL")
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
	assertSummaryReadDoesNotCreateSidecars(t, ctx, root, ids, map[string]string{testUUID: "idle"})
}

func TestSummaryReadsCheckpointedMainWhenSidecarsAbsent(t *testing.T) {
	root := t.TempDir()
	db := openSummary(t, root, "WAL")
	ids := []string{testUUID} // This UUID remains absent from the result.
	want := make(map[string]string)
	for i, tc := range []struct {
		status          string
		nonIdle, killed int
		want            string
	}{
		{"CASCADE_RUN_STATUS_RUNNING", 1, 0, "working"},
		{"CASCADE_RUN_STATUS_IDLE", 1, 0, "working"},
		{"CASCADE_RUN_STATUS_IDLE", 0, 0, "idle"},
		{"CASCADE_RUN_STATUS_RUNNING", 1, 1, "unknown"},
	} {
		id := fmt.Sprintf("00000000-0000-4000-a000-%012d", i)
		if _, err := db.Exec("INSERT INTO conversation_summaries VALUES (?, ?, ?, ?)", id, tc.status, tc.nonIdle, tc.killed); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
		want[id] = tc.want
	}
	checkpointAndCloseSummary(t, db)
	path := filepath.Join(root, summaryDB)
	assertSummarySidecars(t, path)
	got, err := readActivity(context.Background(), root, ids)
	assertSummarySidecars(t, path)
	if err != nil || !maps.Equal(got, want) {
		t.Fatalf("checkpointed main = %v, %v; want %v", got, err, want)
	}
}

func seedWorkingSummary(t *testing.T, root string) string {
	t.Helper()
	db := openSummary(t, root, "WAL")
	if _, err := db.Exec("INSERT INTO conversation_summaries VALUES (?, 'CASCADE_RUN_STATUS_RUNNING',1,0)", testUUID); err != nil {
		t.Fatal(err)
	}
	checkpointAndCloseSummary(t, db)
	path := filepath.Join(root, summaryDB)
	assertSummarySidecars(t, path)
	return path
}

func cycleSummaryWriter(t *testing.T, path string) {
	t.Helper()
	assertSummarySidecars(t, path)
	before, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err := db.Exec("UPDATE conversation_summaries SET status='CASCADE_RUN_STATUS_IDLE',not_fully_idle=0 WHERE conversation_id=?", testUUID); err != nil {
		t.Fatal(err)
	}
	// The commit created both sidecars; the checkpoint and close remove both
	// before the reader can continue past the seam.
	assertSummarySidecars(t, path, "-wal", "-shm")
	checkpointAndCloseSummary(t, db)
	assertSummarySidecars(t, path)
	after, err := os.Lstat(path)
	if err != nil || !os.SameFile(before, after) {
		t.Fatalf("writer cycle changed the main inode: %v", err)
	}
}

func writeSummaryFixture(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
}

func TestSummaryMainOnlyReadRejectsConcurrentChange(t *testing.T) {
	for _, name := range []string{
		"writer-cycle-after-precheck", "writer-cycle-after-query", "sidecar-left-present",
		"namespace-aba", "inplace-write", "rename-over", "ancestor-swap",
	} {
		t.Run(name, func(t *testing.T) {
			parent := filepath.Join(t.TempDir(), "parent")
			root := filepath.Join(parent, "antigravity-cli")
			if err := os.MkdirAll(root, 0700); err != nil {
				t.Fatal(err)
			}
			path := seedWorkingSummary(t, root)
			original, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var present []string
			var retiredRoot string
			var calls int
			change := func() {
				calls++
				switch name {
				case "writer-cycle-after-precheck", "writer-cycle-after-query":
					cycleSummaryWriter(t, path)
				case "sidecar-left-present":
					present = []string{"-wal"}
					writeSummaryFixture(t, path+"-wal", nil)
				case "namespace-aba":
					writeSummaryFixture(t, path+"-wal", nil)
					if err := os.Remove(path + "-wal"); err != nil {
						t.Fatal(err)
					}
				case "inplace-write":
					pageSize := int(binary.BigEndian.Uint16(original[16:18]))
					if pageSize == 1 {
						pageSize = 65536
					}
					if pageSize == 0 || pageSize > len(original) {
						t.Fatalf("invalid fixture page size: %d", pageSize)
					}
					file, err := os.OpenFile(path, os.O_WRONLY, 0)
					if err != nil {
						t.Fatal(err)
					}
					defer file.Close()
					if n, err := file.WriteAt(original[:pageSize], 0); err != nil || n != pageSize {
						t.Fatalf("pwrite fixture page: %d, %v", n, err)
					}
				case "rename-over":
					replacement := filepath.Join(parent, "replacement.db")
					writeSummaryFixture(t, replacement, original)
					if err := os.Rename(replacement, path); err != nil {
						t.Fatal(err)
					}
				case "ancestor-swap":
					if err := os.Rename(parent, parent+".old"); err != nil {
						t.Fatal(err)
					}
					retiredRoot = filepath.Join(parent+".old", filepath.Base(root))
					if err := os.MkdirAll(root, 0700); err != nil {
						t.Fatal(err)
					}
					writeSummaryFixture(t, path, original)
				}
			}
			prevPrecheck, prevQuery := mainOnlyAfterPrecheck, mainOnlyAfterQuery
			t.Cleanup(func() { mainOnlyAfterPrecheck, mainOnlyAfterQuery = prevPrecheck, prevQuery })
			if name == "writer-cycle-after-query" {
				mainOnlyAfterQuery = change
			} else {
				mainOnlyAfterPrecheck = change
			}
			got, err := readActivity(context.Background(), root, []string{testUUID})
			assertSummarySidecars(t, path, present...)
			if retiredRoot != "" {
				assertSummarySidecars(t, filepath.Join(retiredRoot, summaryDB))
			}
			if got != nil || !errors.Is(err, errSummaryChanged) {
				t.Fatalf("main-only read = %v, %v; want nil, errSummaryChanged (seam calls %d)", got, err, calls)
			}
			if calls != 1 {
				t.Fatalf("seam called %d times, want exactly once", calls)
			}
		})
	}
}

func TestSummaryPartialSidecarsStayNoOpen(t *testing.T) {
	for _, tc := range []struct{ name, suffix string }{{"wal-only", "-wal"}, {"shm-only", "-shm"}} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			path := seedWorkingSummary(t, root)
			writeSummaryFixture(t, path+tc.suffix, nil)
			got, err := readActivity(context.Background(), root, []string{testUUID})
			assertSummarySidecars(t, path, tc.suffix)
			if got != nil || err != nil {
				t.Fatalf("partial sidecars = %v, %v; want nil, nil", got, err)
			}
		})
	}
}

func TestSummaryRollbackHeaderWithoutSidecarsIsFault(t *testing.T) {
	root := t.TempDir()
	db := openSummary(t, root, "DELETE")
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, summaryDB)
	assertSummarySidecars(t, path)
	got, err := readActivity(context.Background(), root, []string{testUUID})
	assertSummarySidecars(t, path)
	if got != nil || !errors.Is(err, errSummaryChanged) {
		t.Fatalf("rollback header = %v, %v; want nil, errSummaryChanged", got, err)
	}
}

func TestSummaryMainOnlyReadHonorsCanceledContext(t *testing.T) {
	root := t.TempDir()
	path := seedWorkingSummary(t, root)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	got, err := readActivity(ctx, root, []string{testUUID})
	assertSummarySidecars(t, path)
	if got != nil || !errors.Is(err, errSummaryChanged) || !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled read = %v, %v; want canceled fence error and no value", got, err)
	}
}
