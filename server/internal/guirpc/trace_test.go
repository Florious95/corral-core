package guirpc

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
	"time"
)

func TestGUINativeRequestCauseDoesNotLogPayload(t *testing.T) {
	var logs bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
	defer slog.SetDefault(previous)
	var w *worker
	w = newWorker(inputFunc(func(raw []byte) error {
		var request map[string]any
		if err := json.Unmarshal(raw, &request); err != nil {
			return err
		}
		reply, _ := json.Marshal(map[string]any{"type": "response", "id": request["id"], "command": "get_messages", "success": true, "data": map[string]any{"private": "BODY_MUST_NOT_APPEAR"}})
		w.ingest(reply)
		return nil
	}))
	if _, err := w.request(map[string]any{"type": "get_messages"}, time.Second); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	if _, err := w.requestContext(ctx, map[string]any{"type": "get_messages"}, time.Second); err == nil {
		t.Fatal("past deadline admitted")
	}
	out := logs.String()
	for _, required := range []string{"native_request_ok", "native_request_deadline", "received_bytes", "decode_ns", "deadline_ms", "run_id", "mono_ms"} {
		if !strings.Contains(out, required) {
			t.Fatalf("missing numeric/cause field %s", required)
		}
	}
	if strings.Contains(out, "BODY_MUST_NOT_APPEAR") {
		t.Fatal("private response leaked")
	}
}
