package api

import (
	"testing"
	"time"

	"github.com/agentmirror/agentmirror/internal/discovery"
	"github.com/agentmirror/agentmirror/internal/protocol"
)

func TestSessionCatalogSkipsUnknownWorkspaceCWD(t *testing.T) {
	model := testModel()
	unknown := discovery.Pane{Socket: "/tmp/unknown.sock", PaneID: "%9", Command: "claude"}
	model.Workspaces = append(model.Workspaces, discovery.Workspace{Panes: []discovery.Pane{unknown}})
	// Also guard a custom Discoverer returning an invalid pane inside an
	// otherwise valid workspace, bypassing discovery.buildModel.
	model.Workspaces[0].Panes = append(model.Workspaces[0].Panes, unknown)
	cat := newSessionCatalog()
	cat.rebuild(model, nil, nil)
	listing := &protocol.Listing{ReqID: 1, Seq: 1, Workspaces: buildSnapshot(cat).listing()}
	if len(listing.Workspaces) != 1 || listing.Workspaces[0].Cwd != "/ws/a" || listing.Workspaces[0].SessionCount != 2 {
		t.Fatalf("unknown cwd polluted listing: %+v", listing)
	}
	if cat.entry(sessionRef(unknown)) != nil {
		t.Fatal("unattributable pane entered session catalog")
	}
	if _, err := protocol.MarshalFrame(listing); err != nil {
		t.Fatalf("catalog produced an invalid listing: %v", err)
	}
}

func TestCatalogMarshalFailureRetiresOnlyInvalidAdmission(t *testing.T) {
	e := startWS(t, Options{Token: "test-token", Discoverer: scriptedDiscoverer{model: testModel()}, ListInterval: time.Hour})
	e.auth()
	e.srv.trackersMu.Lock()
	var c *wsConn
	for conn := range e.srv.trackers {
		c = conn
	}
	e.srv.trackersMu.Unlock()
	if c == nil {
		t.Fatal("authenticated connection not tracked")
	}
	q := e.srv.scans
	// The same wire req_id must not cause another admission to be retired.
	bad := &catalogWaiter{c: c, id: 1, req: 71, deadline: time.Now().Add(time.Minute)}
	good := &catalogWaiter{c: c, id: 2, req: 71, deadline: time.Now().Add(time.Hour)}
	q.mu.Lock()
	q.admission = good.id
	q.clients[c] = &catalogClient{waiting: 2}
	q.outstanding[bad.id], q.outstanding[good.id] = bad, good
	q.waiting = 2
	q.mu.Unlock()
	invalid := &protocol.Listing{ReqID: bad.req, Seq: 1, Workspaces: []protocol.Workspace{{Cwd: ""}}}
	if _, err := protocol.MarshalFrame(invalid); err == nil {
		t.Fatal("fixture must violate the unchanged protocol cwd constraint")
	}
	c.sendCatalog(invalid, 0, bad)
	q.mu.Lock()
	badPresent := q.outstanding[bad.id] != nil
	goodPresent := q.outstanding[good.id] == good
	waiting, clientWaiting := q.waiting, 0
	if client := q.clients[c]; client != nil {
		clientWaiting = client.waiting
	}
	q.mu.Unlock()
	if badPresent || !goodPresent || waiting != 1 || clientWaiting != 1 {
		t.Fatalf("wrong admission accounting: bad=%v good=%v waiting=%d client=%d", badPresent, goodPresent, waiting, clientWaiting)
	}
	// Cross the failed admission's absolute deadline without sleeping. It
	// must not turn the metadata error into a delayed catalog_timeout abort.
	q.maintain(bad.deadline)
	if c.ctx.Err() != nil || c.catalogAborted.Load() {
		t.Fatal("catalog serialization failure terminated the physical WebSocket")
	}
	c.sendCatalog(&protocol.Listing{ReqID: good.req, Seq: 1, Workspaces: []protocol.Workspace{}}, 0, good)
	if got := e.readControl().(protocol.Listing); got.ReqID != good.req {
		t.Fatalf("subsequent valid response lost: %+v", got)
	}
}

func TestCatalogMarshalFailurePreservesTerminalStream(t *testing.T) {
	te := startTmuxEnv(t, "cat")
	e := te.wsEnv
	e.sendFrame(&protocol.Subscribe{Ref: te.ref(), Cols: 80, Rows: 24})
	e.sendFrame(&protocol.Input{ReqID: 81, Ref: te.ref(), Text: "before-invalid-catalog\n"})
	if ack := te.waitForMirrorAndInputAck("before-invalid-catalog", 81); !ack.OK {
		t.Fatalf("initial input failed: %+v", ack)
	}
	e.srv.trackersMu.Lock()
	var c *wsConn
	for conn := range e.srv.trackers {
		c = conn
	}
	e.srv.trackersMu.Unlock()
	if c == nil {
		t.Fatal("streaming connection not tracked")
	}
	// Background catalog publications have no waiter. Invalid metadata must
	// not interrupt snapshot/delta consumption or input on this connection.
	c.sendCatalog(&protocol.Listing{Seq: 1, Workspaces: []protocol.Workspace{{Cwd: ""}}}, 0, nil)
	e.sendFrame(&protocol.Input{ReqID: 82, Ref: te.ref(), Text: "after-invalid-catalog\n"})
	if ack := te.waitForMirrorAndInputAck("after-invalid-catalog", 82); !ack.OK {
		t.Fatalf("terminal input failed after metadata error: %+v", ack)
	}
}
