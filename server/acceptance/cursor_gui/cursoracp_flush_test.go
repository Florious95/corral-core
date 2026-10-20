package cursor_gui_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"sync"
	"testing"
	"testing/synctest"

	"github.com/agentmirror/agentmirror/internal/cursoracp"
)

// flushTransport is a deterministic channel transport. It has no clock and no
// network: the test controls every read and can prove when a frame was handed
// to the client without inspecting private queues or locks.
type flushTransport struct {
	reads  chan []byte
	writes chan []byte
	closed chan struct{}
	once   sync.Once
}

func newFlushTransport() *flushTransport {
	return &flushTransport{
		reads:  make(chan []byte),
		writes: make(chan []byte, 32),
		closed: make(chan struct{}),
	}
}

func (t *flushTransport) Read(p []byte) (int, error) {
	select {
	case data := <-t.reads:
		if len(data) == 0 {
			return 0, io.EOF
		}
		return copy(p, data), nil
	case <-t.closed:
		return 0, io.EOF
	}
}

func (t *flushTransport) Write(p []byte) (int, error) {
	data := append([]byte(nil), p...)
	select {
	case t.writes <- data:
		return len(p), nil
	case <-t.closed:
		return 0, cursoracp.ErrClosed
	}
}

func (t *flushTransport) Close() error {
	t.once.Do(func() { close(t.closed) })
	return nil
}

func notificationFrame(t *testing.T, label string) []byte {
	t.Helper()
	return rpcFrame(t, cursoracp.Message{JSONRPC: "2.0", Method: "session/update", Params: json.RawMessage(`{"label":` + strconvQuote(label) + `}`)})
}

func responseFrame(t *testing.T, id json.RawMessage, result json.RawMessage) []byte {
	t.Helper()
	return rpcFrame(t, cursoracp.Message{JSONRPC: "2.0", ID: id, Result: result})
}

func requestFrame(t *testing.T, id string) []byte {
	t.Helper()
	return rpcFrame(t, cursoracp.Message{JSONRPC: "2.0", ID: json.RawMessage(strconvQuote(id)), Method: "session/request_permission", Params: json.RawMessage(`{"scope":"fixture"}`)})
}

func rpcFrame(t *testing.T, message cursoracp.Message) []byte {
	t.Helper()
	encoded, err := cursoracp.Encode(message)
	if err != nil {
		t.Fatal(err)
	}
	return append(encoded, '\n')
}

func strconvQuote(value string) string {
	encoded, _ := json.Marshal(value)
	return string(encoded)
}

func TestFlushNotificationsPrefixBarrierAndReaderProgress(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		transport := newFlushTransport()
		oldStarted := make(chan struct{})
		oldRelease := make(chan struct{})
		newStarted := make(chan struct{})
		newRelease := make(chan struct{})
		client, err := cursoracp.NewClient(transport, cursoracp.ClientOptions{
			OnNotification: func(_ context.Context, message cursoracp.Message) {
				var body struct {
					Label string `json:"label"`
				}
				if err := json.Unmarshal(message.Params, &body); err != nil {
					t.Errorf("notification params: %v", err)
					return
				}
				switch body.Label {
				case "old":
					close(oldStarted)
					<-oldRelease
				case "new":
					close(newStarted)
					<-newRelease
				default:
					t.Errorf("unexpected notification label %q", body.Label)
				}
			},
			OnRequest: func(_ context.Context, message cursoracp.Message) (json.RawMessage, *cursoracp.RPCError) {
				if message.Method != "session/request_permission" {
					t.Errorf("request method=%q", message.Method)
				}
				return json.RawMessage(`{"decision":"deny"}`), nil
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		defer client.Close()

		// The first callback is running and gated. No wall-clock guess is used:
		// the bubble is settled before the Flush snapshot is taken.
		transport.reads <- notificationFrame(t, "old")
		synctest.Wait()
		select {
		case <-oldStarted:
		default:
			t.Fatal("old notification callback did not start")
		}

		// A prompt response must still complete while the old notification
		// callback is blocked: Flush may not pause the reader.
		callDone := make(chan error, 1)
		go func() {
			_, err := client.Call(context.Background(), "session/prompt", json.RawMessage(`{"text":"fixture"}`))
			callDone <- err
		}()
		callFrame := <-transport.writes
		callMessage, err := cursoracp.Decode(bytes.TrimSuffix(callFrame, []byte{'\n'}))
		if err != nil {
			t.Fatal(err)
		}
		transport.reads <- responseFrame(t, callMessage.ID, json.RawMessage(`{"ok":true}`))
		synctest.Wait()
		select {
		case err := <-callDone:
			if err != nil {
				t.Fatalf("Call while callback blocked: %v", err)
			}
		default:
			t.Fatal("reader paused while notification callback was blocked")
		}

		flushDone := make(chan error, 1)
		go func() { flushDone <- client.FlushNotifications(context.Background()) }()
		synctest.Wait()
		select {
		case err := <-flushDone:
			t.Fatalf("Flush completed before running callback released: %v", err)
		default:
		}

		// Reverse RPC must also be serviced while Flush waits.
		transport.reads <- requestFrame(t, "reverse-1")
		synctest.Wait()
		responseFrameBytes := <-transport.writes
		responseMessage, err := cursoracp.Decode(bytes.TrimSuffix(responseFrameBytes, []byte{'\n'}))
		if err != nil {
			t.Fatal(err)
		}
		if string(responseMessage.ID) != `"reverse-1"` || responseMessage.Error != nil {
			t.Fatalf("reverse response=%+v", responseMessage)
		}

		// This notification arrives after Flush captured its target. The old
		// Flush must not extend to this later callback.
		transport.reads <- notificationFrame(t, "new")
		synctest.Wait()
		close(oldRelease)
		// The old Flush target is fixed. It completes after old is released,
		// without waiting for the later notification callback.
		synctest.Wait()
		select {
		case err := <-flushDone:
			if err != nil {
				t.Fatalf("old Flush: %v", err)
			}
		default:
			t.Fatal("old Flush did not complete after its prefix callback")
		}
		select {
		case <-newStarted:
		default:
			t.Fatal("later notification was not delivered")
		}

		laterFlush := make(chan error, 1)
		go func() { laterFlush <- client.FlushNotifications(context.Background()) }()
		synctest.Wait()
		select {
		case err := <-laterFlush:
			t.Fatalf("later Flush completed before later callback release: %v", err)
		default:
		}
		close(newRelease)
		synctest.Wait()
		if err := <-laterFlush; err != nil {
			t.Fatalf("later Flush: %v", err)
		}
	})
}

func TestFlushNotificationsCancellationAndClose(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		transport := newFlushTransport()
		release := make(chan struct{})
		started := make(chan struct{})
		client, err := cursoracp.NewClient(transport, cursoracp.ClientOptions{
			OnNotification: func(context.Context, cursoracp.Message) {
				close(started)
				<-release
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		transport.reads <- notificationFrame(t, "old")
		synctest.Wait()
		select {
		case <-started:
		default:
			t.Fatal("notification callback did not start")
		}

		// A canceled context ends only this waiter; it must not close Client or
		// cancel the callback currently being accounted for.
		ctx, cancel := context.WithCancel(context.Background())
		waiting := make(chan error, 1)
		go func() { waiting <- client.FlushNotifications(ctx) }()
		synctest.Wait()
		cancel()
		synctest.Wait()
		if err := <-waiting; !errors.Is(err, context.Canceled) {
			t.Fatalf("Flush cancellation=%v, want context.Canceled", err)
		}
		if errors.Is(client.Err(), cursoracp.ErrClosed) {
			t.Fatal("Flush cancellation closed Client")
		}
		close(release)
		synctest.Wait()
		if err := client.FlushNotifications(context.Background()); err != nil {
			t.Fatalf("zero-queue Flush=%v", err)
		}
		client.Close()
	})

	synctest.Test(t, func(t *testing.T) {
		transport := newFlushTransport()
		release := make(chan struct{})
		started := make(chan struct{})
		client, err := cursoracp.NewClient(transport, cursoracp.ClientOptions{
			OnNotification: func(context.Context, cursoracp.Message) {
				close(started)
				<-release
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		transport.reads <- notificationFrame(t, "close")
		synctest.Wait()
		<-started
		waiting := make(chan error, 1)
		go func() { waiting <- client.FlushNotifications(context.Background()) }()
		synctest.Wait()
		client.Close()
		synctest.Wait()
		select {
		case err := <-waiting:
			if !errors.Is(err, cursoracp.ErrClosed) {
				t.Fatalf("Flush after Close=%v, want ErrClosed", err)
			}
		default:
			t.Fatal("Client.Close did not finish Flush waiter")
		}
		close(release)
		synctest.Wait()
	})
}
