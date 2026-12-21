package spawnmeter

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestBeginClassifiesOutcomesOnce(t *testing.T) {
	before := Read(OverlayTmux)

	Begin(nil, OverlayTmux)(nil)
	Begin(context.Background(), OverlayTmux)(errors.New("exit status 1"))
	expired, cancel := context.WithTimeout(context.Background(), 0)
	defer cancel()
	<-expired.Done()
	Begin(expired, OverlayTmux)(errors.New("signal: killed"))
	stopped, stop := context.WithCancel(context.Background())
	stop()
	done := Begin(stopped, OverlayTmux)
	done(errors.New("signal: killed"))
	done(nil) // a second report is ignored

	got := Read(OverlayTmux)
	want := Counts{Started: before.Started + 4, OK: before.OK + 1, Failed: before.Failed + 1, Timeout: before.Timeout + 1, Canceled: before.Canceled + 1}
	if got != want {
		t.Fatalf("counts=%+v want %+v", got, want)
	}
}

func TestSummaryListsOnlyNonZeroPurposes(t *testing.T) {
	Begin(nil, TmuxVersion)(nil)
	s := Summary{}.LogValue().String()
	if s == "none" || !strings.Contains(s, "tmux_version=") {
		t.Fatalf("summary=%q", s)
	}
	if Read(numPurposes) != (Counts{}) || Purpose(200).String() != "unknown" {
		t.Fatal("out-of-range purpose must read as zero/unknown")
	}
}
