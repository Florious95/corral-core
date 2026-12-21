package guirpc

import (
	"context"
	"encoding/json"
	"testing"
)

func TestPiLiveOwnerColdFinalToolResultUpdatesProvedExistingPrefixCard(t *testing.T) {
	h, budget := openHistory(t, []map[string]any{toolRow("native-call", "", "actual-call")})
	before := getPage(t, h, "initial", h.initial)
	if len(before.Items) != 1 || before.Items[0].ToolPhase != "pending" {
		t.Fatal("fixture real prefix call missing")
	}
	p := newPiLiveOwner("source", budget)
	defer p.close()
	// Attach after execution_end but before real toolResult persistence: no start/update/end was observed.
	if delta, err := p.apply(1, []byte(`{"type":"message_start","message":{"role":"toolResult","toolCallId":"actual-call","content":[]}}`)); err != nil || len(delta.upserts) != 0 {
		t.Fatal("unexpected result start", err)
	}
	delta, err := p.apply(2, []byte(`{"type":"message_end","message":{"role":"toolResult","toolCallId":"actual-call","toolName":"same-tool","content":[{"type":"text","text":"FINAL_RESULT"}],"isError":false}}`))
	if err != nil {
		t.Fatal(err)
	}
	orphan := onlyLiveCell(t, delta)
	if !orphan.orphanResult || orphan.bodyKnown || orphan.arguments != nil || orphan.output != "FINAL_RESULT" || orphan.item.ToolPhase != "succeeded" || orphan.item.ContentState != "observed_suffix" {
		t.Fatal("cold authoritative result lost or fake arguments invented")
	}
	charged := budget.used
	if _, err := p.apply(3, []byte(`{"type":"agent_settled"}`)); err != nil {
		t.Fatal(err)
	}
	if budget.used != charged || len(p.snapshot()) != 1 {
		t.Fatal("another native record retired an unadopted final result")
	}
	bindings, err := h.bindActiveTools(context.Background(), []piLiveCell{orphan})
	if err != nil {
		t.Fatal(err)
	}
	defer bindings.close()
	projected, err := bindings.canonical(orphan)
	if err != nil {
		t.Fatal(err)
	}
	if projected.item.ID != before.Items[0].ID || projected.item.ToolID != before.Items[0].ID || projected.output != "FINAL_RESULT" || projected.item.ToolPhase != "succeeded" {
		t.Fatal("late cold result appended a second card or lost final output")
	}
	if projected.item.BodyRef != "" || projected.bodyKnown {
		t.Fatal("old args-only ref/unknown arguments falsely became complete output body")
	}
	entry, err := h.readLocation(context.Background(), bindings.byOwner[orphan.item.ID].location)
	if err != nil {
		t.Fatal(err)
	}
	_, args, err := nativeBody(entry, 0)
	if err != nil || !json.Valid(args) || string(args) != `{"same":"arguments"}` {
		t.Fatal("native call arguments not recoverable from the proved owner", string(args), err)
	}
	// Simulate the view accepting the canonical cell/body into its own charged cache, not a clock tick.
	if !budget.reserve(projected.charge()) {
		t.Fatal("fixture view cache admission")
	}
	p.releaseCompleted([]string{orphan.item.ID})
	if len(p.snapshot()) != 0 {
		t.Fatal("accepted orphan owner leaked")
	}
	visible := map[string]string{before.Items[0].ID: "pending"}
	visible[projected.item.ID] = projected.item.ToolPhase
	if len(visible) != 1 || visible[before.Items[0].ID] != "succeeded" {
		t.Fatal("canonical upsert was not exactly the original card")
	}
	budget.release(projected.charge())
}
func TestPiLiveOwnerPreFCoveredOrphanDoesNotBecomeDuplicateActiveCard(t *testing.T) {
	p := newPiLiveOwner("source", &windowCacheBudget{})
	defer p.close()
	delta, err := p.apply(1, []byte(`{"type":"message_end","message":{"role":"toolResult","toolCallId":"actual-call","content":[{"type":"text","text":"done"}]}}`))
	if err != nil || len(delta.upserts) != 1 {
		t.Fatal(err)
	}
	if len(p.prefixActiveSnapshot()) != 0 || len(p.snapshot()) != 1 || len(p.prefixCovered()) != 1 {
		t.Fatal("pre-F persisted result was duplicated or released without proof")
	}
	// Only after validating a same-F native prefix may its covered identities be released.
	p.releaseCompleted(p.prefixCovered())
	if len(p.cells) != 0 || p.budget.used != 0 {
		t.Fatal("covered orphan resources leaked")
	}
}
func TestPiLiveOwnerCompletionRemainsChargedUntilExplicitPublication(t *testing.T) {
	p := newPiLiveOwner("source", &windowCacheBudget{})
	defer p.close()
	_, err := p.apply(1, []byte(`{"type":"message_start","message":{"role":"assistant","content":[]}}`))
	if err != nil {
		t.Fatal(err)
	}
	delta, err := p.apply(2, []byte(`{"type":"message_end","message":{"role":"assistant","content":[{"type":"text","text":"full final body"}]}}`))
	if err != nil {
		t.Fatal(err)
	}
	cell := onlyLiveCell(t, delta)
	before := p.budget.used
	_, err = p.apply(3, []byte(`{"type":"agent_settled"}`))
	if err != nil {
		t.Fatal(err)
	}
	if before == 0 || p.budget.used != before || len(p.cells) != 1 || len(p.snapshot()) != 0 {
		t.Fatal("completion ownership released on arrival rather than publication")
	}
	p.releaseCompleted([]string{cell.item.ID})
	if p.budget.used != 0 {
		t.Fatal("published completion cache leaked")
	}
}
