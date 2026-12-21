package bridge

import (
	"os"
	"reflect"
	"testing"
	"time"
)

// The record is the launch proof a shell-rooted pane cannot give, but only for
// the Pi it started: same root, born after the hand-off, and once pinned only that process.
func TestLaunchRecordSpeaksOnlyForTheProcessItStarted(t *testing.T) {
	self := os.Getpid()
	birth, err := processBirth(self)
	if err != nil {
		t.Skip("process birth unavailable here")
	}
	stamp, _ := processStamp(self)
	args := []string{"pi", "--mode", "rpc", "--session", "/s.jsonl"}
	unbound := encodeNativeLaunch(nativeLaunch{Args: args, Root: 77, After: birth.Add(-time.Second).UnixNano()})
	if got, ok := launchedArguments(unbound, self, 77); !ok || !reflect.DeepEqual(got, args) {
		t.Fatalf("unbound record for a fresh child = %q %v", got, ok)
	}
	if _, ok := launchedArguments(unbound, self, 78); ok {
		t.Fatal("another pane root must not claim the record")
	}
	stale := encodeNativeLaunch(nativeLaunch{Args: args, Root: 77, After: birth.Add(time.Second).UnixNano()})
	if _, ok := launchedArguments(stale, self, 77); ok {
		t.Fatal("a process born before the hand-off is not the launched one")
	}
	late := encodeNativeLaunch(nativeLaunch{Args: args, Root: 77, After: birth.Add(-2 * nativeLaunchWindow).UnixNano()})
	if _, ok := launchedArguments(late, self, 77); ok {
		t.Fatal("an unbound record expires after the startup window")
	}
	pinned := encodeNativeLaunch(nativeLaunch{Args: args, Root: 77, After: 1, PID: self, Started: stamp})
	if _, ok := launchedArguments(pinned, self, 77); !ok {
		t.Fatal("the pinned process keeps its launch")
	}
	other := encodeNativeLaunch(nativeLaunch{Args: args, Root: 77, After: 1, PID: self + 1, Started: stamp})
	if _, ok := launchedArguments(other, self, 77); ok {
		t.Fatal("a record pinned to another process proves nothing")
	}
	if _, ok := launchedArguments("not base64 !", self, 77); ok {
		t.Fatal("garbage must not decode")
	}
}
