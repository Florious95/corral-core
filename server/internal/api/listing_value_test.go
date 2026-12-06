package api

import (
	"context"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/agentmirror/agentmirror/internal/discovery"
	"github.com/agentmirror/agentmirror/internal/nodeprobe"
	"github.com/agentmirror/agentmirror/internal/protocol"
)

type listingValueSampler struct {
	node    atomic.Pointer[nodeprobe.Node]
	started chan struct{}
	once    sync.Once
}

func (s *listingValueSampler) set(name *string, activity, health string) {
	s.node.Store(&nodeprobe.Node{Session: "s", PaneID: "%1", Provider: "pi", SessionName: name, State: activity, Activity: activity, Health: health})
}

func (s *listingValueSampler) Sample(_ context.Context, socket string) (nodeprobe.Report, error) {
	s.once.Do(func() { close(s.started) })
	n := *s.node.Load()
	n.Socket = socket
	if name := n.SessionName; name != nil {
		value := *name // independent allocation on every scan, as with fresh JSON
		n.SessionName = &value
	}
	return nodeprobe.Report{SchemaVersion: 1, Socket: socket, Nodes: []nodeprobe.Node{n}}, nil
}

func TestListingUsesSessionNameValue(t *testing.T) {
	const socket = "/fixture/catalog.sock"
	model := func(cols int) *discovery.Model {
		pane := discovery.Pane{Socket: socket, Session: "s", PaneID: "%1", CWD: "/workspace", Command: "pi", Width: cols, Height: 24}
		return &discovery.Model{Workspaces: []discovery.Workspace{{CWD: pane.CWD, Panes: []discovery.Pane{pane}}}}
	}
	a, b, empty := "A", "B", ""
	sampler := &listingValueSampler{started: make(chan struct{})}
	sampler.set(&a, "idle", "normal")
	d := &mutableDiscoverer{model: model(80)}
	e := startWS(t, Options{Token: "test-token", Discoverer: d, Nodeprobe: sampler, ListInterval: time.Hour})
	e.auth()
	select {
	case <-sampler.started: // authentication's initial scan is in flight or complete
	case <-time.After(5 * time.Second):
		t.Fatal("initial catalog scan did not start")
	}
	var id uint32
	list := func(peer *wsEnv) (protocol.Listing, []protocol.ListDelta) {
		t.Helper()
		id++
		peer.sendFrame(protocol.List{ReqID: id})
		var deltas []protocol.ListDelta
		for {
			switch f := peer.readControlDraining().(type) {
			case protocol.ListDelta:
				deltas = append(deltas, f)
			case protocol.Listing:
				if f.ReqID != id || len(f.Workspaces) != 1 || len(f.Workspaces[0].Sessions) != 1 {
					t.Fatalf("unexpected listing: %+v", f)
				}
				return f, deltas
			default:
				t.Fatalf("unexpected frame %T: %+v", f, f)
			}
		}
	}
	first, _ := list(e)
	initial := first.Workspaces[0].Sessions[0]
	if initial.Ref != socket+"\x1f%1" || initial.Cols != 80 || initial.SessionName == nil || *initial.SessionName != a {
		t.Fatalf("invalid initial projection: %+v", initial)
	}
	second, _ := list(e)
	if second.Seq != first.Seq {
		t.Fatalf("unchanged listing seq = %d, want %d", second.Seq, first.Seq)
	}
	peer, _ := catalogPeer(t, e, nil)
	baseline, deltas := list(peer)
	if baseline.Seq != second.Seq || len(deltas) != 0 {
		t.Fatalf("observer baseline = %d deltas=%v", baseline.Seq, deltas)
	}
	seq := second.Seq
	for _, step := range []struct {
		name             *string
		cols             int
		activity, health string
		changed          bool
	}{
		{&a, 80, "idle", "normal", false},
		{&b, 80, "idle", "normal", true},
		{&b, 80, "idle", "normal", false},
		{nil, 80, "idle", "normal", true},
		{&empty, 80, "idle", "normal", true},
		{&empty, 81, "idle", "normal", true},
		{&empty, 81, "idle", "normal", false},
		{&empty, 81, "working", "normal", true},
		{&empty, 81, "working", "normal", false},
		{&empty, 81, "working", "abnormal", true},
		{&empty, 81, "working", "abnormal", false},
	} {
		sampler.set(step.name, step.activity, step.health)
		d.set(model(step.cols))
		if step.changed {
			seq++
		}
		updated, extra := list(e)
		fence, deltas := list(peer) // serialized after the driver's scan, on observer's FIFO
		want := initial
		want.Cols, want.SessionName = uint16(step.cols), step.name
		want.Activity, want.Status, want.Health = step.activity, step.activity, step.health
		if updated.Seq != seq || fence.Seq != seq || len(extra) != 0 || !reflect.DeepEqual(updated.Workspaces[0].Sessions[0], want) || !reflect.DeepEqual(fence.Workspaces[0].Sessions[0], want) {
			t.Fatalf("expected seq %d session %+v; driver %+v extra=%v observer %+v", seq, want, updated, extra, fence)
		}
		if !step.changed {
			if len(deltas) != 0 {
				t.Fatalf("unchanged session produced deltas: %+v", deltas)
			}
		} else if len(deltas) != 1 || deltas[0].Seq != seq || len(deltas[0].AddedSessions)+len(deltas[0].RemovedRefs) != 0 || !reflect.DeepEqual(deltas[0].ChangedSessions, []protocol.Session{want}) {
			t.Fatalf("expected exactly one full changed session at %d, got %+v", seq, deltas)
		}
	}
}
