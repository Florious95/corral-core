package nodeprobe

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func warmNodeFixture(t *testing.T, bin string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := exec.CommandContext(ctx, bin, "-S", "/s").Run(); err != nil {
		t.Fatalf("warm fixture: %v", err)
	}
}

func TestRunnerRejectsMalformedNode(t *testing.T) {
	for _, tc := range []struct {
		name, cause string
		change      func(*Node)
	}{
		{"missing_session", "missing structural identity", func(n *Node) { n.Session = "" }},
		{"missing_pane", "missing structural identity", func(n *Node) { n.PaneID = "" }},
		{"empty_provider", "empty provider", func(n *Node) { n.Provider = "" }},
		{"invalid_activity", "invalid activity", func(n *Node) { n.Activity = "other" }},
		{"state_diverges", "state/activity divergence", func(n *Node) { n.State = "working" }},
		{"invalid_health", "invalid health", func(n *Node) { n.Health = "other" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			n := node("a", "%0", 0, "pi", "idle", "normal")
			tc.change(&n)
			payload, err := json.Marshal(report("/s", n))
			if err != nil {
				t.Fatal(err)
			}
			bin := filepath.Join(t.TempDir(), "nodeprobe")
			if err := os.WriteFile(bin, []byte("#!/bin/sh\nprintf '%s' '"+string(payload)+"'\n"), 0700); err != nil {
				t.Fatal(err)
			}
			warmNodeFixture(t, bin)
			got, err := NewRunner(Capability{Binary: bin}).Sample(context.Background(), "/s")
			if err == nil || errors.Is(err, context.DeadlineExceeded) || strings.Contains(err.Error(), "killed") ||
				!strings.Contains(err.Error(), "node=0: "+tc.cause) || len(got.Nodes) != 0 {
				t.Fatalf("nodes=%v err=%v, want no nodes and node=0: %s", got.Nodes, err, tc.cause)
			}
		})
	}
}
