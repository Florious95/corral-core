package api

import (
	"context"
	"maps"
	"reflect"
	"testing"

	"github.com/agentmirror/agentmirror/internal/discovery"
	"github.com/agentmirror/agentmirror/internal/nodeprobe"
)

type nativeActivityFixture func(context.Context, []discovery.Pane, map[string]nodeprobe.Observation) (map[string]string, map[string]string)

func (f nativeActivityFixture) Project(ctx context.Context, panes []discovery.Pane, observations map[string]nodeprobe.Observation) (map[string]string, map[string]string) {
	return f(ctx, panes, observations)
}

func (nativeActivityFixture) Close() {}

func TestNativeObservationsProjectWorkingThroughBothCatalogsWithoutMutatingCache(t *testing.T) {
	agy := discovery.Pane{Socket: "/owned", PaneID: "%1", CWD: "/repo", WindowName: "agy-window", Width: 88, Height: 26}
	other := discovery.Pane{Socket: "/owned", PaneID: "%2", CWD: agy.CWD, WindowName: "codex-window", Width: 82, Height: 24}
	model := &discovery.Model{Workspaces: []discovery.Workspace{{CWD: agy.CWD, Panes: []discovery.Pane{agy, other}}}}
	agyRef, otherRef := sessionRef(agy), sessionRef(other)
	cached := map[string]nodeprobe.Observation{
		agyRef:   {Provider: "antigravity", Activity: "unknown", Health: "unknown"},
		otherRef: {Provider: "codex", Activity: "idle", Health: "normal"},
	}
	before := maps.Clone(cached)
	const title = "A | native title"
	s := &Server{agyNames: nativeActivityFixture(func(_ context.Context, panes []discovery.Pane, observations map[string]nodeprobe.Observation) (map[string]string, map[string]string) {
		if len(panes) != 2 || !maps.Equal(observations, before) {
			t.Errorf("wrong native input: %v / %v", panes, observations)
		}
		return map[string]string{agyRef: title, otherRef: "not a Codex override"}, map[string]string{agyRef: "working", otherRef: "working"}
	})}
	l1Obs, l1Titles := s.nativeObservations(context.Background(), model, cached)
	catalog := newSessionCatalog()
	catalog.rebuild(model, l1Obs, l1Titles)
	snapshot := buildSnapshot(catalog)
	if got := snapshot.byCWD[agy.CWD].WorkingCount; got != 1 {
		t.Fatalf("working count = %d, want one", got)
	}
	l2Obs, l2Titles := s.nativeObservations(context.Background(), model, cached)
	l1Agy := snapshot.byRef[agyRef]
	if l1Agy.Activity != "working" || l1Agy.Status != "working" || l1Agy.Name != title || l1Agy.Health != "unknown" {
		t.Fatalf("unexpected agy row: %+v", l1Agy)
	}
	if l2Agy := sessionFromPane(agy, l2Obs[agyRef], l2Titles[agyRef]); !reflect.DeepEqual(l1Agy, l2Agy) {
		t.Fatalf("L1/L2 differ: %+v / %+v", l1Agy, l2Agy)
	}
	otherWant := sessionFromPane(other, before[otherRef], "")
	if got := snapshot.byRef[otherRef]; !reflect.DeepEqual(got, otherWant) {
		t.Fatalf("non-agy row changed: %+v", got)
	}
	if got := sessionFromPane(other, l2Obs[otherRef], l2Titles[otherRef]); !reflect.DeepEqual(got, otherWant) {
		t.Fatalf("non-agy L2 row changed: %+v", got)
	}
	if !maps.Equal(cached, before) {
		t.Fatalf("shared inventory observations mutated: %v", cached)
	}
}
