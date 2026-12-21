package guirpc

import "testing"

func TestPiLiveOwnerMarkerStateAndAttemptEndDoNotInventSettled(t *testing.T) {
	p := newPiLiveOwner("source", &windowCacheBudget{})
	defer p.close()
	state := liveApply(t, p, 1, `{"type":"response","command":"get_state","success":true,"data":{"isStreaming":true,"isCompacting":false,"pendingMessageCount":2}}`).state
	if state == nil || !state.Running || state.Queued != 2 {
		t.Fatal("cold marker running/queued state missing")
	}
	if delta := liveApply(t, p, 2, `{"type":"agent_end","willRetry":true}`); delta.state != nil || !p.running {
		t.Fatal("attempt end falsely settled the live owner")
	}
	state = liveApply(t, p, 3, `{"type":"agent_settled"}`).state
	if state == nil || state.Running {
		t.Fatal("actual native settled was ignored")
	}
	state = liveApply(t, p, 4, `{"type":"compaction_start"}`).state
	if state == nil || !state.Running {
		t.Fatal("actual compaction omitted")
	}
	liveApply(t, p, 5, `{"type":"compaction_end"}`)
	if p.compacting {
		t.Fatal("actual compaction completion omitted")
	}
}

func TestPiLiveOwnerCurrentCompactionAndQueueEventsOverrideMarkerWithoutPolling(t *testing.T) {
	p := newPiLiveOwner("source", &windowCacheBudget{})
	defer p.close()
	state := liveApply(t, p, 1, `{"type":"compaction_start","reason":"manual"}`).state
	if !p.compacting || state == nil || !state.Running {
		t.Fatal("current native compaction_start omitted")
	}
	liveApply(t, p, 2, `{"type":"response","command":"get_state","success":true,"data":{"isStreaming":false,"isCompacting":true,"pendingMessageCount":0}}`)
	state = liveApply(t, p, 3, `{"type":"compaction_end"}`).state
	if p.compacting || state == nil || state.Running {
		t.Fatal("current native compaction_end did not clear marker state")
	}
	state = liveApply(t, p, 4, `{"type":"queue_update","steering":["steering body not retained"],"followUp":["follow-up body not retained"]}`).state
	if state == nil || state.Queued != 2 || p.queued != 2 || state.Running {
		t.Fatal("queue arrays were not counted independently of running")
	}
	state = liveApply(t, p, 5, `{"type":"queue_update","steering":[],"followUp":[]}`).state
	if state == nil || state.Queued != 0 || p.queued != 0 {
		t.Fatal("queue drain required another poll")
	}
}
