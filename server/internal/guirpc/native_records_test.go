package guirpc

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestNativeHistoryOversizeRejectsCaptureButPreservesLaterIngress(t *testing.T) {
	for _, chunkSize := range []int{1, 137, 700, 4096} {
		t.Run(fmt.Sprint(chunkSize), func(t *testing.T) {
			s, writes := cutSession(t)
			freezes := 0
			done := make(chan cutResult, 1)
			go func() {
				cut, err := s.w.capturePiCut(s.ctx, "real-owner", "", func(uint64) (any, error) {
					freezes++
					return nil, nil
				})
				done <- cutResult{cut, err}
			}()
			marker := takeCutWrite(t, writes, "get_state")
			cutReply(s, marker, `{"sessionId":"actual-session"}`)
			query := takeCutWrite(t, writes, "get_entries")
			line := fmt.Sprintf(`{"id":%q,"type":"response","command":"get_entries","success":true,"data":{"entries":["%s"]}}`, query["id"], strings.Repeat("x", 1000))
			observed, dropped := 0, int64(0)
			s.w.onNativeRecord = func(ordinal uint64, raw []byte) {
				observed++
				if ordinal != 3 {
					t.Errorf("real later ordinal=%d want3", ordinal)
				}
			}
			r := nativeRecordReader{w: s.w, limit: 256, accept: s.ingest, onDrop: func(n int64) { dropped = n }}
			payload := line + "\n" + `{"type":"agent_settled"}` + "\n"
			for len(payload) > 0 {
				n := min(len(payload), chunkSize)
				if err := r.feed([]byte(payload[:n])); err != nil {
					t.Fatal(err)
				}
				if len(r.buffer) > r.limit {
					t.Fatal("unbounded buffer")
				}
				payload = payload[n:]
			}
			result := <-done
			if !errors.Is(result.err, errNativeHistoryLimit) || result.cut.ordinal != 0 || freezes != 0 {
				t.Fatalf("partial response committed: %+v err=%v freezes=%d", result.cut, result.err, freezes)
			}
			if observed != 1 || dropped != int64(len(line)) || s.ctx.Err() != nil || r.dropID != "" {
				t.Fatalf("later ingress lost: observed=%d bytes=%d/%d nativeErr=%v", observed, dropped, len(line), s.ctx.Err())
			}
			if err := s.w.sendUser([]byte(`{"type":"prompt","message":"new input"}`)); err != nil {
				t.Fatal(err)
			}
			takeCutWrite(t, writes, "prompt")
			s.w.inputGate.mu.Lock()
			pending := len(s.w.inputGate.queries)
			s.w.inputGate.mu.Unlock()
			if pending != 0 {
				t.Fatalf("drained query leaked routing tombstone: %d", pending)
			}
		})
	}
}

func TestNativeHistoryLateOversizeDoesNotInvalidateFreshCapture(t *testing.T) {
	s, writes := cutSession(t)
	ctx, cancel := context.WithCancel(s.ctx)
	done := make(chan cutResult, 1)
	start := func(ctx context.Context) {
		go func() {
			cut, err := s.w.capturePiCut(ctx, "owner", "", func(n uint64) (any, error) { return n, nil })
			done <- cutResult{cut, err}
		}()
	}
	start(ctx)
	marker := takeCutWrite(t, writes, "get_state")
	cutReply(s, marker, `{"sessionId":"actual-session"}`)
	old := takeCutWrite(t, writes, "get_entries")
	cancel()
	if result := <-done; result.err == nil {
		t.Fatal("cancelled capture accepted")
	}
	start(s.ctx)
	marker = takeCutWrite(t, writes, "get_state")
	cutReply(s, marker, `{"sessionId":"actual-session"}`)
	fresh := takeCutWrite(t, writes, "get_entries")
	r := nativeRecordReader{w: s.w, limit: 256, accept: s.ingest}
	late := fmt.Sprintf(`{"type":"response","id":%q,"data":"%s"}`, old["id"], strings.Repeat("x", 700)) + "\n"
	if err := r.feed([]byte(late)); err != nil {
		t.Fatal(err)
	}
	cutReply(s, fresh, `{"entries":[],"leafId":null}`)
	result := <-done
	if result.err != nil || result.cut.ordinal != 4 {
		t.Fatalf("late reply harmed new capture: %+v err=%v", result.cut, result.err)
	}
}

func TestNativeHistoryUnknownOversizeRetainsFramingFailure(t *testing.T) {
	for _, prefix := range []string{
		`{"type":"message_update","delta":"`,
		`{"type":"response","id":"worker:unknown","data":"`,
		`{"data":"`, // no header proof before an oversized body
	} {
		s, _ := cutSession(t)
		r := nativeRecordReader{w: s.w, limit: 256, accept: func([]byte) { t.Fatal("oversize published") }}
		if err := r.feed([]byte(prefix + strings.Repeat("x", 1000))); !errors.Is(err, errNativeRecordLimit) {
			t.Fatalf("unknown record was silently drained: %v", err)
		}
	}
}

func TestNativeHistoryLateRoutingRegistryIsBounded(t *testing.T) {
	g := newNativeInputGate()
	for i := 0; i < 33; i++ {
		f, err := g.begin(context.Background(), "owner")
		if err != nil {
			t.Fatal(err)
		}
		f.freeze = func(uint64) (any, error) { t.Fatal("no actual reply"); return nil, nil }
		err = g.bindQuery(f, fmt.Sprint(i))
		g.invalidate(f)
		if (i < 32 && err != nil) || (i == 32 && err == nil) {
			t.Fatalf("pending=%d err=%v", i, err)
		}
	}
	if len(g.queries) != 32 {
		t.Fatal(len(g.queries))
	}
	g.droppedQuery("0")
	if len(g.queries) != 31 {
		t.Fatal("consumed late record did not free one slot")
	}
}
