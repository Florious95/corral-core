package api

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"sync/atomic"
	"testing"

	"github.com/agentmirror/agentmirror/internal/protocol"
)

type archiveObserver struct {
	countingOverlay
	starts, stops atomic.Int64
}

func (o *archiveObserver) Start(ctx context.Context, socket string) error {
	o.starts.Add(1)
	return o.countingOverlay.Start(ctx, socket)
}

func (o *archiveObserver) Stop() { o.stops.Add(1); o.countingOverlay.Stop() }

func TestArchivedOverlaySubscribeAndClose(t *testing.T) {
	log, err := os.CreateTemp(t.TempDir(), "overlay-log")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = log.Close() })
	var observer archiveObserver
	opts := overlayTestOpts(&observer.countingOverlay)
	opts.OverlayCapturer = &observer
	opts.Log = slog.New(slog.NewJSONHandler(log, nil))
	// startWS registers Server.Close later, so this check runs after it returns.
	t.Cleanup(func() {
		if observer.stops.Load() < 1 {
			t.Error("Server.Close did not stop the injected overlay capturer")
		}
	})
	e := startWS(t, opts)
	e.auth()
	barrier := func(id uint32) {
		t.Helper()
		e.sendFrame(protocol.List{ReqID: id})
		got := e.readControl()
		if l, ok := got.(protocol.Listing); !ok || l.ReqID != id {
			t.Fatalf("after overlay control got %+v, want listing %d only", got, id)
		}
		if observer.starts.Load() != 0 || observer.CaptureCount() != 0 {
			t.Fatalf("archived overlay: starts=%d captures=%d", observer.starts.Load(), observer.CaptureCount())
		}
	}
	e.sendFrame(protocol.OverlaySubscribe{Socket: "fixture-sock", Cols: 81, Rows: 25})
	barrier(1)
	e.sendFrame(protocol.OverlayUnsubscribe{})
	barrier(2)
	if observer.stops.Load() != 0 {
		t.Fatal("archived subscription touched the capturer before close")
	}
	r, err := os.Open(log.Name())
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	matches := 0
	dec := json.NewDecoder(r)
	for {
		var record map[string]any
		if err := dec.Decode(&record); err == io.EOF {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		if record["msg"] == "overlay: subscribe archived no-op" {
			matches++
			if record["level"] != "INFO" || record["requested"] != "fixture-sock" || record["cols"] != float64(81) || record["rows"] != float64(25) {
				t.Fatalf("archive log fields = %v", record)
			}
		}
	}
	if matches != 1 {
		t.Fatalf("archive log count = %d, want 1", matches)
	}
}
