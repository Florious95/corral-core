package bridge

import (
	"bytes"
	"os"
	"testing"
	"time"
)

// Hold the same attachMu that spans attach and first registration. Output is
// real pipe I/O; teardown must not abandon its reader before ownership is known.
// This forces the legal interleaving, not a claim of natural reproduction rate.
func TestFanoutWaitsForOwnerTeardown(t *testing.T) {
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	s := &sharedPipe{socket: "/unused-lifecycle-test.sock", target: "%0", reader: reader, gen: 1, fanoutDone: done, subs: make(map[uint64]*streamSubscriber)}
	s.attachMu.Lock()
	locked := true
	t.Cleanup(func() {
		if locked {
			s.attachMu.Unlock()
		}
		_ = writer.Close()
		_ = reader.Close()
		select {
		case <-done:
		case <-time.After(3 * time.Second):
			t.Error("fanout did not release its reader")
		}
	})
	go s.fanout(reader, done, 1)
	if _, err := writer.Write([]byte("pre-registration noise")); err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
		t.Fatal("fanout exited before owner-checked teardown could decide")
	case <-time.After(100 * time.Millisecond):
	}
	sub := &streamSubscriber{data: make(chan []byte, streamSubscriberQueueChunks), loss: make(chan error, 1)}
	s.mu.Lock()
	s.subs[0], s.refs = sub, 1
	s.mu.Unlock()
	s.attachMu.Unlock()
	locked = false
	const marker = "registered-subscriber-still-receives"
	if _, err := writer.Write([]byte(marker)); err != nil {
		t.Fatal(err)
	}
	var received []byte
	timer := time.NewTimer(3 * time.Second)
	defer timer.Stop()
	for !bytes.Contains(received, []byte(marker)) {
		select {
		case data, ok := <-sub.data:
			if !ok {
				t.Fatal("subscriber closed after retaining the pipe generation")
			}
			received = append(received, data...)
		case <-timer.C:
			t.Fatal("retained generation stopped forwarding new output")
		}
	}
}
