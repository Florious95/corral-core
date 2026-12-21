package api

import (
	"testing"
	"time"

	"github.com/agentmirror/agentmirror/internal/discovery"
)

type nativePruneCall struct {
	cwd    string
	before time.Time
	keep   map[string]struct{}
}
type recordingNativePruner struct {
	fakeConversations
	calls []nativePruneCall
}

func (p *recordingNativePruner) Prune(cwd string, before time.Time, keep map[string]struct{}) {
	p.calls = append(p.calls, nativePruneCall{cwd, before, keep})
}

type handoffPruner struct {
	recordingNativePruner
	refs []string
}

func (p *handoffPruner) HandoffRefs(string, time.Time) []string { return p.refs }

func TestPruneRetainsOnlyAcceptedPiRouteDuringHandoff(t *testing.T) {
	pane := discovery.Pane{Socket: "/synthetic/socket", PaneID: "%1", CWD: "/one"}
	ref := sessionRef(pane)
	entry := &sessionEntry{ref: ref, pane: pane}
	entry.observation.Provider = "pi"
	pruner := &handoffPruner{refs: []string{ref, "never accepted"}}
	s := &Server{catalog: newSessionCatalog(), conversations: pruner,
		inventorySamples: &inventorySampler{entries: map[string]*inventorySample{pane.Socket: {}}}}
	s.catalog.byRef[ref] = entry
	for _, cwd := range []string{"/one", ""} {
		next := newSessionCatalog()
		retained := s.retainHandoffs(next, cwd, time.Now())
		if len(retained) != 1 || next.entry(ref) != entry || len(next.list()) != 1 {
			t.Fatal("overlapping scan lost the accepted route or added an unknown one")
		}
		if len(s.retainHandoffs(next, cwd, time.Now())) != 0 {
			t.Fatal("overwrote a current observation")
		}
	}
	if len(s.inventorySamples.entries) != 0 {
		t.Fatal("unknown provider from a replacement can poison the next scan")
	}
	if len(s.retainHandoffs(newSessionCatalog(), "/other", time.Now())) != 0 {
		t.Fatal("handed off a pane in the wrong workspace")
	}
	pruner.refs = nil
	if len(s.retainHandoffs(newSessionCatalog(), "", time.Now())) != 0 {
		t.Fatal("fresh missing pane was not retired")
	}
}

func TestAcceptedCatalogPrunesNativeBridgesWithoutDeletingOtherWorkspaces(t *testing.T) {
	one := discovery.Pane{Socket: "/synthetic/socket", PaneID: "%1", CWD: "/one"}
	two := discovery.Pane{Socket: one.Socket, PaneID: "%2", CWD: "/two"}
	catalog := newSessionCatalog()
	catalog.rebuild(&discovery.Model{Workspaces: []discovery.Workspace{{CWD: one.CWD, Panes: []discovery.Pane{one}}, {CWD: two.CWD, Panes: []discovery.Pane{two}}}}, nil, nil)
	p := &recordingNativePruner{}
	s := &Server{catalog: catalog, conversations: p, workspaceCatalogs: map[string]workspaceCatalog{one.CWD: {started: time.Unix(100, 0), catalog: catalog}}}
	s.publishWorkspaceCatalog(one.CWD, time.Unix(300, 0), newSessionCatalog())
	if len(p.calls) != 1 || p.calls[0].cwd != one.CWD || len(p.calls[0].keep) != 0 {
		t.Fatal("scoped deletion was not reconciled")
	}
	// An older global scan cannot restore a ref deleted by the newer scoped
	// inventory, or cancel a still-live ref in the other workspace.
	s.pruneWorkspaceCatalogsLocked(time.Unix(200, 0))
	call := p.calls[1]
	if call.cwd != "" || len(call.keep) != 1 {
		t.Fatal("global retirement ignored authoritative overlays")
	}
	if _, ok := call.keep[sessionRef(two)]; !ok {
		t.Fatal("other workspace ref was not protected")
	}
	if _, ok := call.keep[sessionRef(one)]; ok {
		t.Fatal("stale global catalog resurrected deleted ref")
	}
	s.publishWorkspaceCatalog(one.CWD, time.Unix(150, 0), catalog)
	if len(p.calls) != 2 {
		t.Fatal("rejected stale publication retired native refs")
	}
}
