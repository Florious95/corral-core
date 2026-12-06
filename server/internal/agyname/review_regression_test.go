package agyname

import (
	"github.com/agentmirror/agentmirror/internal/discovery"
	"testing"
)

func TestTransientLookupErrorRetriesOnExistingScan(t *testing.T) {
	for _, failure := range []string{"process table", "FD list"} {
		t.Run(failure, func(t *testing.T) {
			root := fixtureRoot(t)
			key := procKey{11, 2, 3}
			source := &fakeProcSource{table: []process{{key: procKey{10, 1, 0}, tty: 7}, {key: key, parent: 10, group: 11, foreground: 11, tty: 7, comm: "antigravity"}}, paths: map[procKey][]string{key: fixtureFiles(t, root, testUUID, "name")}, fileErrors: make(map[procKey]int)}
			if failure == "process table" {
				source.walkErrors = 1
			} else {
				source.fileErrors[key] = 1
			}
			b := newBinder(source)
			pane, obs := fixturePane()
			b.reconcile([]discovery.Pane{pane}, obs)
			if len(b.refs) != 0 || len(b.procs) != 0 {
				t.Fatal("transient error was cached as a permanent negative binding")
			}
			b.reconcile([]discovery.Pane{pane}, obs)
			if b.procs[key] == nil || b.procs[key].uuid != testUUID {
				t.Fatal("existing next scan did not retry errored lookup")
			}
		})
	}
}
