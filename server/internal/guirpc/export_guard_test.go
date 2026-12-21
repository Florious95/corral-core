package guirpc

import (
	"bytes"
	"context"
	"testing"

	"github.com/agentmirror/agentmirror/internal/bridge"
)

func TestExportOperationPreservesCaptureAndSourceWhileExcludingMutationAndInput(t *testing.T) {
	for _, retire := range []bool{false, true} {
		name := "export"
		if retire {
			name = "mutation"
		}
		t.Run(name, func(t *testing.T) {
			var input bytes.Buffer
			w := newWorker(&input)
			s := &session{w: w, process: bridge.NativeProcess{Provider: "pi", Mode: ModeRPC}}
			generation := w.sourceGeneration.Load()
			fence, err := w.inputGate.begin(context.Background(), "owned-capture")
			if err != nil {
				t.Fatal(err)
			}
			defer w.inputGate.invalidate(fence)
			if err := s.beginSessionOperation(retire); err != nil {
				t.Fatal(err)
			}
			if retire {
				if w.sourceGeneration.Load() != generation+1 || fence.state.Load() != 2 {
					t.Fatal("real mutation failed to retire its source/capture")
				}
			} else {
				if w.sourceGeneration.Load() != generation || fence.state.Load() != 0 || fence.ctx.Err() != nil {
					t.Fatal("read-only export invalidated native capture/source")
				}
			}
			if s.beginHistory() == nil || s.beginSessionOperation(false) == nil {
				t.Fatal("concurrent session operation bypassed exclusion")
			}
			// Finish this fixture capture before testing input admission, not by invalidating the source.
			w.inputGate.invalidate(fence)
			if w.sendUser([]byte(`{"type":"prompt","message":"blocked"}`)) == nil || input.Len() != 0 {
				t.Fatal("export/mutation allowed user input across its identity checks")
			}
			if err := w.send([]byte(`{"type":"get_state"}`)); err != nil {
				t.Fatal("internal state query blocked", err)
			}
			s.endHistory()
			if err := w.sendUser([]byte(`{"type":"prompt","message":"after export"}`)); err != nil {
				t.Fatal("input gate not released", err)
			}
			if err := s.beginSessionOperation(false); err != nil {
				t.Fatal("operation gate not released", err)
			}
			s.endHistory()
		})
	}
}

func TestExportOperationRejectsUnsupportedIdentityBeforeChangingAnyGate(t *testing.T) {
	for _, process := range []bridge.NativeProcess{{Provider: "pi", Mode: ModeTUI}, {Provider: "unknown", Mode: ModeRPC}} {
		w := newWorker(&bytes.Buffer{})
		s := &session{w: w, process: process}
		generation := w.sourceGeneration.Load()
		if s.beginSessionOperation(false) == nil {
			t.Fatal("unverified capability admitted")
		}
		if s.switching || w.switching || w.sourceGeneration.Load() != generation {
			t.Fatal("rejection changed a gate or source")
		}
	}
}
