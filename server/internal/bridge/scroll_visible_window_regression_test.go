package bridge

import (
	"context"
	"strings"
	"testing"
)

// TestMouseTrackingScrollNeverCapturesViewport freezes the mouse=1 branch:
// SGR bytes are the pane's own input protocol, so no copy-mode entry and no
// history capture may be added to that path. The fake tmux logs every call
// other than list-panes/display-message, so a capture-pane would show up here.
func TestMouseTrackingScrollNeverCapturesViewport(t *testing.T) {
	script, logPath := fakeTmuxScrollScript(t, "1")
	useFakeTmux(t, script, logPath)

	pane := NewPane("/sock/x", "%0")
	if err := pane.InjectScroll(context.Background(), -2); err != nil {
		t.Fatalf("InjectScroll: %v", err)
	}
	calls := readArgvLog(t, logPath)
	for _, call := range calls {
		if strings.Contains(call, "copy-mode") || strings.Contains(call, "capture-pane") {
			t.Fatalf("mouse-tracking path must not enter/capture copy-mode, calls=%q", calls)
		}
	}
	one := sgrWheelHexLine(64)
	want := "send-keys -H -t %0 " + one + " " + one
	if len(calls) != 1 || calls[0] != want {
		t.Fatalf("mouse-tracking SGR argv=%q, want exactly [%q]", calls, want)
	}
}
