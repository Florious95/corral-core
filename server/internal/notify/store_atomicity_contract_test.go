package notify_test

import (
	"context"
	"errors"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/agentmirror/agentmirror/internal/api"
	"github.com/agentmirror/agentmirror/internal/notify"
	"github.com/agentmirror/agentmirror/internal/protocol"
	"github.com/coder/websocket"
)

func openStore(t *testing.T, dir string) *notify.Store {
	t.Helper()
	s, err := notify.New(dir)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func blockPersistence(t *testing.T, dir string) string {
	t.Helper()
	path := filepath.Join(dir, "notifications.json.tmp")
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	return path
}

func requireWriteFailure(t *testing.T, blocker string, err error) {
	t.Helper()
	var pathErr *os.PathError
	if !errors.As(err, &pathErr) || pathErr.Path != blocker {
		t.Fatalf("wanted persistence failure at %s, got %v", blocker, err)
	}
}

func TestNotificationPersistenceFailureIsAtomic(t *testing.T) {
	dir := t.TempDir()
	store := openStore(t, dir)
	s := api.NewServer(api.Options{Token: "test-token", NotificationStore: store, DiscoverySocketDirs: []string{}, ListInterval: time.Hour})
	defer s.Close()
	h := httptest.NewServer(s.Handler())
	defer h.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	conn, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(h.URL, "http")+"/ws", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.CloseNow()
	send := func(f protocol.Typed) {
		t.Helper()
		data, err := protocol.MarshalFrame(f)
		if err != nil {
			t.Fatal(err)
		}
		if err := conn.Write(ctx, websocket.MessageText, data); err != nil {
			t.Fatal(err)
		}
	}
	read := func() protocol.Typed {
		t.Helper()
		_, data, err := conn.Read(ctx)
		if err != nil {
			t.Fatal(err)
		}
		f, err := protocol.UnmarshalFrame(data)
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	send(protocol.Auth{Token: "test-token", Capabilities: []string{"notifications_v1"}})
	if ack, ok := read().(protocol.AuthAck); !ok || !ack.OK {
		t.Fatalf("auth: %+v", ack)
	}
	fence := func(id uint32) {
		t.Helper()
		send(protocol.List{ReqID: id})
		if got := read(); got.FrameType() != protocol.TypeListing || got.(protocol.Listing).ReqID != id {
			t.Fatalf("expected only listing %d, got %+v", id, got)
		}
	}
	fence(1)
	before := store.State()
	blocker := blockPersistence(t, dir)
	req := notify.Request{RequestID: "retry-me", Body: "unique payload"}
	_, _, err = s.PublishNotification(ctx, req)
	requireWriteFailure(t, blocker, err)
	if got := store.State().HeadSeq; got != before.HeadSeq {
		t.Fatalf("head after failed persistence = %s, want %s", got, before.HeadSeq)
	}
	if state, view := store.State(), store.NewView(nil); state != before || len(view.Records) != 0 {
		t.Fatalf("failure altered state/history: %+v / %+v", state, view)
	}
	fence(2)
	if err := os.Remove(blocker); err != nil {
		t.Fatal(err)
	}
	r, dupe, err := s.PublishNotification(ctx, req)
	if err != nil || dupe || r.Seq != "1" {
		t.Fatalf("retry: %+v duplicate=%v err=%v", r, dupe, err)
	}
	if f, ok := read().(protocol.NotificationRecord); !ok || f.ID != r.ID {
		t.Fatalf("retry push: %+v, want %s", f, r.ID)
	}
	r2, dupe, err := s.PublishNotification(ctx, req)
	if err != nil || !dupe || r2.ID != r.ID || r2.Seq != r.Seq {
		t.Fatalf("duplicate: %+v duplicate=%v err=%v", r2, dupe, err)
	}
	fence(3)
	reopened := openStore(t, dir)
	if records := reopened.NewView(nil).Records; len(records) != 1 || records[0].ID != r.ID || records[0].Seq != r.Seq || records[0].Body != req.Body {
		t.Fatalf("reopened history: %+v", records)
	}
	next, dupe, err := reopened.Accept(notify.Request{RequestID: "next", Body: "next payload"})
	if err != nil || dupe || next.Seq != "2" {
		t.Fatalf("next after reopen: %+v duplicate=%v err=%v", next, dupe, err)
	}

	if old, dup, err := openStore(t, dir).Accept(req); err != nil || !dup || old.ID != r.ID || old.Seq != r.Seq {
		t.Fatalf("older request dedup after second reopen: %+v duplicate=%v err=%v", old, dup, err)
	}

	t.Run("full_ring", func(t *testing.T) {
		dir := t.TempDir()
		s := openStore(t, dir)
		request := func(i int) notify.Request {
			return notify.Request{RequestID: fmt.Sprintf("req-%d", i), Body: "payload"}
		}
		for i := 0; i < notify.MaxRecords; i++ {
			if _, dup, err := s.Accept(request(i)); err != nil || dup {
				t.Fatalf("seed %d: dup=%v err=%v", i, dup, err)
			}
		}
		state, records := s.State(), s.NewView(nil).Records
		if len(records) != notify.MaxRecords {
			t.Fatalf("seeded %d records, want %d", len(records), notify.MaxRecords)
		}
		blocker := blockPersistence(t, dir)
		req := request(notify.MaxRecords)
		_, _, err := s.Accept(req)
		requireWriteFailure(t, blocker, err)
		if got := s.State(); got != state {
			t.Fatalf("full-ring failure: got %+v, want %+v", got, state)
		}
		if old, dup, err := s.Accept(request(0)); err != nil || !dup || old.ID != records[0].ID {
			t.Fatalf("oldest dedup after failure: %+v dup=%v err=%v", old, dup, err)
		}
		if err := os.Remove(blocker); err != nil {
			t.Fatal(err)
		}
		added, dup, err := s.Accept(req)
		if err != nil || dup || added.Seq != strconv.Itoa(notify.MaxRecords+1) {
			t.Fatalf("full-ring retry: %+v dup=%v err=%v", added, dup, err)
		}
		if again, dup, err := s.Accept(req); err != nil || !dup || again.ID != added.ID {
			t.Fatalf("full-ring repeat: %+v dup=%v err=%v", again, dup, err)
		}
		reopened := openStore(t, dir)
		got := reopened.NewView(nil).Records
		if len(got) != len(records) || got[len(got)-1].ID != added.ID || reopened.State().RetainedFromSeq != records[1].Seq {
			t.Fatalf("full-ring reopen: %d records, state %+v", len(got), reopened.State())
		}
		for i := 0; i < len(got)-1; i++ {
			if got[i].ID != records[i+1].ID {
				t.Fatalf("full-ring reopen: record %d = %s, want %s", i, got[i].ID, records[i+1].ID)
			}
		}
		if old, dup, err := reopened.Accept(request(1)); err != nil || !dup || old.ID != records[1].ID || old.Seq != records[1].Seq {
			t.Fatalf("oldest retained dedup after reopen: %+v dup=%v err=%v", old, dup, err)
		}
		if next, dup, err := reopened.Accept(request(notify.MaxRecords + 1)); err != nil || dup || next.Seq != strconv.Itoa(notify.MaxRecords+2) {
			t.Fatalf("seq after full-ring reopen: %+v dup=%v err=%v", next, dup, err)
		}
	})
}
