package guirpc

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/agentmirror/agentmirror/internal/protocol"
)

func publishRangeUser(t *testing.T, s *session, v *piSourceWindow, text string) protocol.ConversationUpdate {
	t.Helper()
	raw, _ := json.Marshal(map[string]any{"type": "message_end", "message": map[string]any{"role": "user", "content": []any{map[string]any{"type": "text", "text": text}}}})
	s.ingest(raw)
	change, err := v.Next(context.Background())
	if err != nil || change.Update == nil {
		t.Fatal("native-shaped publication", change, err)
	}
	if err = v.Applied(v.meta.SourceEpoch, change.Update.CommitSeq); err != nil {
		t.Fatal(err)
	}
	return *change.Update
}
func rangeRequest(v *piSourceWindow) protocol.ConversationHistoryRequest {
	A := v.applied
	return protocol.ConversationHistoryRequest{Ref: v.ref, ViewID: v.view, RequestID: "range", Op: "live_range", Cursor: v.meta.WindowToken, AppliedSeq: &A}
}
func TestPiLiveRangeRecovers1501PostHChangesWithoutClosingOrAdvancingClient(t *testing.T) {
	rows := []map[string]any{}
	parent := ""
	for i := 0; i < 60; i++ {
		id := fmt.Sprintf("h-%d", i)
		rows = append(rows, historyRow(id, parent, "user", id))
		parent = id
	}
	s, v, h, writes := sourceViewFixture(t, rows)
	sourceCut(t, s, v, writes)
	sourceSeal(t, v, h)
	for i := 0; i < 1501; i++ {
		publishRangeUser(t, s, v, fmt.Sprintf("post-H-%d", i))
	}
	request := rangeRequest(v)
	before := v.applied
	seen := map[string]bool{}
	priorTo := ""
	for n := 0; n < 30; n++ {
		result, err := v.LiveRange(context.Background(), request)
		if err != nil {
			t.Fatal(err)
		}
		page := result.Page
		encoded, _ := json.Marshal(page)
		if len(encoded) > protocol.ConversationPageBytes || len(page.Records) > 80 || page.BaseSnapshotSeq != v.meta.SnapshotSeq || page.ReadSeq != before || priorTo != "" && page.CoveredFrom != priorTo {
			t.Fatal("coverage boundary", len(encoded), page)
		}
		for _, record := range page.Records {
			if record.Item == nil || seen[record.Item.ID] || record.Item.Revision <= v.meta.SnapshotSeq || record.Item.Revision > page.ReadSeq {
				t.Fatal("not a unique committed post-H cell", record)
			}
			seen[record.Item.ID] = true
		}
		result.Close()
		if !page.More {
			break
		}
		priorTo = page.CoveredTo
		request.Cursor = page.NextCursor
	}
	if len(seen) != 1501 || v.applied != before || !v.Valid() {
		t.Fatal("range lost cells/changed Applied/source", len(seen), v.applied, before)
	}
	page, err := v.History(context.Background(), protocol.ConversationHistoryRequest{ViewID: v.view, RequestID: "H", Op: "initial", Cursor: v.meta.WindowToken})
	if err != nil || len(page.Items) != 40 {
		t.Fatal("H changed", page, err)
	}
	for _, item := range page.Items {
		if seen[item.ID] {
			t.Fatal("post-H leaked into immutable H")
		}
	}
	v.Close()
	if v.source.budget.used != 0 {
		t.Fatal("index/tombstone charge leaked", v.source.budget.used)
	}
}
func TestPiLiveRangeKeepsHRemovalAndCapturedResultChargedThroughClose(t *testing.T) {
	s, v, h, writes := sourceViewFixture(t, nil)
	s.ingest([]byte(`{"type":"message_start","message":{"role":"assistant","content":[{"type":"text","text":"kept"},{"type":"text","text":"will-remove"}]}}`))
	sourceCut(t, s, v, writes)
	sourceSeal(t, v, h)
	s.ingest([]byte(`{"type":"message_end","message":{"role":"assistant","content":[{"type":"text","text":"kept-new"}]}}`))
	change, err := v.Next(context.Background())
	if err != nil || change.Update == nil || len(change.Update.Removes) != 1 {
		t.Fatal("actual H removal not published", change, err)
	}
	result, err := v.LiveRange(context.Background(), rangeRequest(v))
	if err != nil {
		t.Fatal(err)
	}
	removed := false
	for _, record := range result.Page.Records {
		if record.RemovedID == change.Update.Removes[0] && record.OrderKey != "" && record.Revision == change.Update.CommitSeq {
			removed = true
		}
	}
	if !removed {
		t.Fatal("H deletion can resurrect", result.Page)
	}
	v.Close()
	if v.source.budget.used <= 0 {
		t.Fatal("inflight result was prematurely uncharged")
	}
	result.Close()
	result.Close()
	if v.source.budget.used != 0 {
		t.Fatal("captured range leaked", v.source.budget.used)
	}
}
func TestPiLiveRangeDoesNotReadDesiredAndRejectsOtherIntervalCursor(t *testing.T) {
	s, v, h, writes := sourceViewFixture(t, nil)
	sourceCut(t, s, v, writes)
	sourceSeal(t, v, h)
	for i := 0; i < 90; i++ {
		publishRangeUser(t, s, v, fmt.Sprintf("committed-%d", i))
	}
	s.ingest([]byte(`{"type":"message_end","message":{"role":"user","content":[{"type":"text","text":"UNCOMMITTED"}]}}`))
	request := rangeRequest(v)
	result, err := v.LiveRange(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	page := result.Page
	result.Close()
	if len(page.Records) != 80 || !page.More {
		t.Fatal("not a bounded indexed page", page)
	}
	for _, record := range page.Records {
		if record.Item.Summary == "UNCOMMITTED" {
			t.Fatal("desired content published by HTTP")
		}
	}
	request.Cursor = page.NextCursor
	other := "different-interval"
	request.FromOrder = &other
	if result, err := v.LiveRange(context.Background(), request); err != HistoryError("stale_range") || result != nil {
		t.Fatal("cursor crossed interval", result, err)
	}
	if !v.Valid() {
		t.Fatal("bad subcursor retired healthy view")
	}
}
func TestPiLiveRangeCountsEscapingAndTombstonesInCompleteEnvelope(t *testing.T) {
	s, v, h, writes := sourceViewFixture(t, nil)
	sourceCut(t, s, v, writes)
	sourceSeal(t, v, h)
	for i := 0; i < 100; i++ {
		publishRangeUser(t, s, v, strings.Repeat("\x01", 1024))
	}
	request := rangeRequest(v)
	count := 0
	for n := 0; n < 20; n++ {
		result, err := v.LiveRange(context.Background(), request)
		if err != nil {
			t.Fatal(err)
		}
		page := result.Page
		encoded, _ := json.Marshal(page)
		if len(encoded) > 128<<10 || len(page.Records) > 80 || len(page.Records) == 0 {
			t.Fatal("no bounded progress", len(encoded), len(page.Records))
		}
		count += len(page.Records)
		result.Close()
		if !page.More {
			break
		}
		request.Cursor = page.NextCursor
	}
	if count != 100 {
		t.Fatal("escaped range lost records", count)
	}
}
