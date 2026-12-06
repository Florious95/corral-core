package api

import (
	"testing"

	"github.com/agentmirror/agentmirror/internal/discovery"
	"github.com/agentmirror/agentmirror/internal/nodeprobe"
)

func TestCatalogRetainsIdentifiedProviderWithUnknownActivity(t *testing.T) {
	pane := discovery.Pane{Socket: "/fixture/socket", Session: "agent", PaneID: "%0", CWD: "/fixture/project", WindowName: "agent", Width: 80, Height: 24}
	model := &discovery.Model{Workspaces: []discovery.Workspace{{CWD: pane.CWD, Panes: []discovery.Pane{pane}}}}
	for _, tt := range []struct {
		provider string
		want     int
	}{{"antigravity", 1}, {"pi", 1}, {"unknown", 0}, {"", 0}} {
		t.Run(tt.provider, func(t *testing.T) {
			observations := map[string]nodeprobe.Observation{sessionRef(pane): {Provider: tt.provider, Activity: "unknown", Health: "unknown"}}
			filtered := filterModelToIdentifiedAgents(model, observations)
			catalog := newSessionCatalog()
			catalog.rebuild(filtered, observations, nil)
			snapshot := buildSnapshot(catalog)
			if len(snapshot.byRef) != tt.want || len(filtered.Workspaces) != tt.want {
				t.Fatalf("provider=%q catalog=%+v model=%+v", tt.provider, snapshot, filtered)
			}
			if tt.want == 1 {
				session := snapshot.byRef[sessionRef(pane)]
				if session.Provider != tt.provider || session.Activity != "unknown" || session.Status != "unknown" || session.Health != "unknown" {
					t.Fatalf("axes changed: %+v", session)
				}
				if ws := snapshot.byCWD[pane.CWD]; ws.SessionCount != 1 || ws.WorkingCount != 0 {
					t.Fatalf("unknown activity counted as working: %+v", ws)
				}
			}
		})
	}
}
