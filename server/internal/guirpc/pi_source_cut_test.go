package guirpc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"
)

type cutResult struct {
	cut nativeIngressCut
	err error
}

func cutSession(t *testing.T) (*session, chan map[string]any) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	writes := make(chan map[string]any, 8)
	w := newWorker(contextInputFunc(func(ctx context.Context, raw []byte) error {
		var request map[string]any
		if err := json.Unmarshal(raw, &request); err != nil {
			return err
		}
		select {
		case writes <- request:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}))
	w.sessionID = "actual-session" // production captures begin only after initial native state confirmation
	s := &session{ctx: ctx, cancel: cancel, w: w}
	t.Cleanup(func() { cancel(); w.shutdown() })
	return s, writes
}
func takeCutWrite(t *testing.T, writes <-chan map[string]any, kind string) map[string]any {
	t.Helper()
	select {
	case command := <-writes:
		if command["type"] != kind {
			t.Fatalf("expected %s, got %v", kind, command)
		}
		return command
	case <-time.After(time.Second):
		t.Fatalf("no %s write", kind)
		return nil
	}
}
func cutReply(s *session, command map[string]any, data string) {
	s.ingest([]byte(fmt.Sprintf(`{"type":"response","command":%q,"id":%q,"success":true,"data":%s}`, command["type"], command["id"], data)))
}
func TestPiSourceCutUsesActualWorkerMarkerQueryAndPreFilterIngress(t *testing.T) {
	for round := 0; round < 40; round++ {
		s, writes := cutSession(t)
		observed := 0
		s.w.onNativeRecord = func(ordinal uint64, raw []byte) {
			observed++
			if int(ordinal) != observed {
				t.Errorf("ordinal=%d records=%d", ordinal, observed)
			}
		}
		done := make(chan cutResult, 1)
		go func() {
			cut, err := s.w.capturePiCut(s.ctx, "process/session/branch", "native-last", func(ordinal uint64) (any, error) { return observed, nil })
			done <- cutResult{cut, err}
		}()
		marker := takeCutWrite(t, writes, "get_state")
		// A successor input is already trying to write while the marker awaits its reply.
		inputDone := make(chan error, 1)
		go func() { inputDone <- s.w.sendUser([]byte(`{"type":"prompt","message":"next"}`)) }()
		select {
		case command := <-writes:
			t.Fatalf("successor bypassed marker: %v", command)
		default:
		}
		s.ingest([]byte(`{"type":"message_end","message":{"role":"toolResult","toolCallId":"actual-call","content":[]}}`))
		cutReply(s, marker, `{"sessionId":"actual-session","isStreaming":true,"isCompacting":false,"pendingMessageCount":0}`)
		query := takeCutWrite(t, writes, "get_entries")
		if query["since"] != "native-last" {
			t.Fatal(query)
		}
		s.ingest([]byte(`{"type":"message_update","assistantMessageEvent":{"type":"text_delta","contentIndex":0,"delta":"partial"}}`))
		cutReply(s, query, `{"entries":[],"leafId":"native-last"}`)
		result := <-done
		if result.err != nil || result.cut.ordinal != 4 || result.cut.state != 4 {
			t.Fatalf("F/state wrong: %+v err=%v", result.cut, result.err)
		}
		// Tool result and internal marker/query all participated before legacy's filters/waiters.
		if !json.Valid(result.cut.marker) || !json.Valid(result.cut.data) {
			t.Fatal("reply data missing")
		}
		takeCutWrite(t, writes, "prompt")
		if err := <-inputDone; err != nil {
			t.Fatal(err)
		}
		s.ingest([]byte(`{"type":"agent_end"}`))
		if result.cut.ordinal != 4 || result.cut.state != 4 {
			t.Fatal("late state changed the frozen cut")
		}
	}
}
func TestPiSourceCutUrgentPreemptionAndLateReplyCannotCommit(t *testing.T) {
	s, writes := cutSession(t)
	done := make(chan cutResult, 1)
	go func() {
		cut, err := s.w.capturePiCut(s.ctx, "source-a", "", func(uint64) (any, error) { return "must not publish", nil })
		done <- cutResult{cut, err}
	}()
	marker := takeCutWrite(t, writes, "get_state")
	if err := s.w.sendUser([]byte(`{"type":"abort"}`)); err != nil {
		t.Fatal(err)
	}
	takeCutWrite(t, writes, "abort")
	if result := <-done; result.err == nil {
		t.Fatal("preempted capture succeeded")
	}
	cutReply(s, marker, `{"sessionId":"a"}`)
	s.w.mu.Lock()
	s.w.sessionID = "b" // new owner was confirmed before its fresh capture, not guessed from the old reply
	s.w.clearCatalogLocked()
	s.w.mu.Unlock()
	go func() {
		cut, err := s.w.capturePiCut(s.ctx, "source-b", "", func(ordinal uint64) (any, error) { return ordinal, nil })
		done <- cutResult{cut, err}
	}()
	freshMarker := takeCutWrite(t, writes, "get_state")
	cutReply(s, freshMarker, `{"sessionId":"b"}`)
	query := takeCutWrite(t, writes, "get_entries")
	cutReply(s, query, `{"entries":[],"leafId":null}`)
	result := <-done
	if result.err != nil || result.cut.ordinal != 3 {
		t.Fatalf("late old marker adopted: %+v %v", result.cut, result.err)
	}
}
func TestPiSourceCutMutationAndShortParentDeadlineReleaseInput(t *testing.T) {
	for _, mutation := range []bool{false, true} {
		t.Run(fmt.Sprint(mutation), func(t *testing.T) {
			s, writes := cutSession(t)
			ctx, cancel := context.WithTimeout(s.ctx, 30*time.Millisecond)
			defer cancel()
			done := make(chan cutResult, 1)
			go func() {
				cut, err := s.w.capturePiCut(ctx, "source", "", func(uint64) (any, error) { return nil, errors.New("changed") })
				done <- cutResult{cut, err}
			}()
			marker := takeCutWrite(t, writes, "get_state")
			if mutation {
				// The native ingress remains free while a mutation retires this source owner.
				s.w.setSwitching(true)
				cutReply(s, marker, `{"sessionId":"old"}`)
			}
			result := <-done
			if result.err == nil {
				t.Fatal("invalid capture committed")
			}
			s.w.setSwitching(false)
			if err := s.w.sendUser([]byte(`{"type":"prompt","message":"not replayed"}`)); err != nil {
				t.Fatal(err)
			}
			takeCutWrite(t, writes, "prompt")
		})
	}
}
func TestPiSourceCutRejectsUnknownOwnerAtQueryIngress(t *testing.T) {
	s, writes := cutSession(t)
	s.w.sessionID = "source"
	done := make(chan cutResult, 1)
	go func() {
		cut, err := s.w.capturePiCut(s.ctx, "source", "", func(uint64) (any, error) { return nil, errNativeFence })
		done <- cutResult{cut, err}
	}()
	marker := takeCutWrite(t, writes, "get_state")
	cutReply(s, marker, `{"sessionId":"source"}`)
	query := takeCutWrite(t, writes, "get_entries")
	cutReply(s, query, `{"entries":[],"leafId":null}`)
	if result := <-done; result.err == nil {
		t.Fatal("epoch mismatch committed")
	}
	if err := s.w.sendUser([]byte(`{"type":"abort"}`)); err != nil {
		t.Fatal(err)
	}
	takeCutWrite(t, writes, "abort")
}
