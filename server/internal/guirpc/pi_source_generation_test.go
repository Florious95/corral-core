package guirpc

import (
	"testing"
)

func TestPiSourceCutMarkerIdentityChangeRejectsBeforeQueryAndReleasesInput(t *testing.T) {
	s, writes := cutSession(t)
	before := s.w.sourceGeneration.Load()
	done := make(chan cutResult, 1)
	go func() {
		cut, err := s.w.capturePiCut(s.ctx, "old-source", "old-native-entry", func(uint64) (any, error) { t.Error("changed owner reached freezer"); return nil, nil })
		done <- cutResult{cut, err}
	}()
	marker := takeCutWrite(t, writes, "get_state")
	cutReply(s, marker, `{"sessionId":"different-native-session","sessionFile":""}`)
	if result := <-done; result.err == nil {
		t.Fatal("changed marker source became a snapshot")
	}
	if s.w.sourceGeneration.Load() == before {
		t.Fatal("real session change did not advance source generation")
	}
	select {
	case command := <-writes:
		t.Fatalf("query/input was emitted for stale source: %v", command)
	default:
	}
	if err := s.w.sendUser([]byte(`{"type":"prompt","message":"one fresh explicit input"}`)); err != nil {
		t.Fatal(err)
	}
	takeCutWrite(t, writes, "prompt")
}
