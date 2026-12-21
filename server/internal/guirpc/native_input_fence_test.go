package guirpc

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestCaptureGateKeepsLaterInputBehindIngressCapture(t *testing.T) {
	for n := 0; n < 100; n++ {
		g := newNativeInputGate()
		f, err := g.begin(context.Background(), "owner")
		if err != nil {
			t.Fatal(err)
		}
		var captured atomic.Bool
		finished := make(chan error, 1)
		go func() {
			finished <- g.write(context.Background(), nil, false, func(context.Context) error {
				if !captured.Load() {
					return errors.New("ordinary native input escaped capture")
				}
				return nil
			})
		}()
		if err = g.write(context.Background(), f, false, func(context.Context) error { return nil }); err != nil {
			t.Fatal(err)
		}
		captured.Store(true)
		if !g.captured(f) {
			t.Fatal("ingress capture rejected")
		}
		if err = <-finished; err != nil {
			t.Fatal(err)
		}
		f.cancel()
	}
}
func TestCaptureRegistrationWaitsForPredecessorWriteButNotItsReply(t *testing.T) {
	g := newNativeInputGate()
	entered := make(chan struct{})
	release := make(chan struct{})
	done := make(chan error, 1)
	var written atomic.Bool
	go func() {
		done <- g.write(context.Background(), nil, false, func(context.Context) error { close(entered); <-release; written.Store(true); return nil })
	}()
	<-entered
	capture := make(chan *nativeCaptureFence, 1)
	go func() {
		f, err := g.begin(context.Background(), "owner")
		if err != nil {
			done <- err
			return
		}
		capture <- f
	}()
	close(release)
	f := <-capture
	if !written.Load() {
		t.Fatal("fence overtook admitted predecessor input")
	}
	// No predecessor reply was supplied: registering must not wait for a prompt/tool run to finish.
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	g.invalidate(f)
}
func TestUrgentInputInvalidatesSnapshotBeforeWriting(t *testing.T) {
	g := newNativeInputGate()
	f, err := g.begin(context.Background(), "owner")
	if err != nil {
		t.Fatal(err)
	}
	err = g.write(context.Background(), nil, true, func(context.Context) error {
		if f.state.Load() != 2 {
			return errors.New("urgent input wrote before invalidation")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if g.captured(f) {
		t.Fatal("late snapshot committed after emergency input")
	}
	if err = g.write(context.Background(), f, false, func(context.Context) error { t.Fatal("invalid fence wrote query"); return nil }); !errors.Is(err, errNativeFence) {
		t.Fatal(err)
	}
}
func TestCaptureCancellationReleasesWaitingInputsWithoutAReply(t *testing.T) {
	g := newNativeInputGate()
	ctx, cancel := context.WithCancel(context.Background())
	f, err := g.begin(ctx, "owner")
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- g.write(context.Background(), nil, false, func(context.Context) error { return nil }) }()
	cancel()
	select {
	case err = <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("cancelled fence leaked waiting native input")
	}
	if f.state.Load() != 2 || g.captured(f) {
		t.Fatal("cancelled capture resurrected")
	}
}
func TestCaptureWriteDeadlineUsesFenceContextAndDoesNotHoldResponseLocks(t *testing.T) {
	g := newNativeInputGate()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	f, err := g.begin(ctx, "owner")
	if err != nil {
		t.Fatal(err)
	}
	err = g.write(context.Background(), f, false, func(writeCtx context.Context) error { <-writeCtx.Done(); return writeCtx.Err() })
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	if g.captured(f) {
		t.Fatal("deadline snapshot committed")
	}
	if err = g.write(context.Background(), nil, false, func(context.Context) error { return nil }); err != nil {
		t.Fatal(err)
	}
}
