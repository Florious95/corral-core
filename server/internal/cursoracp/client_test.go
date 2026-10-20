package cursoracp

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"sync"
	"testing"
	"time"
)

func fixtureClient(t *testing.T, options ClientOptions) (*Client, net.Conn) {
	t.Helper()
	a, b := net.Pipe()
	c, err := NewClient(a, options)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { b.Close(); c.Close() })
	return c, b
}

func TestClientBidirectionalNamespacesAndNull(t *testing.T) {
	called := make(chan Message, 1)
	c, peer := fixtureClient(t, ClientOptions{OnRequest: func(ctx context.Context, m Message) (json.RawMessage, *RPCError) {
		called <- m
		return json.RawMessage(`{"outcome":{"outcome":"cancelled"}}`), nil
	}})
	peerDone := make(chan error, 1)
	go func() {
		scan := bufio.NewScanner(peer)
		if !scan.Scan() {
			peerDone <- errors.New("missing outbound")
			return
		}
		request, err := Decode(scan.Bytes())
		if err != nil {
			peerDone <- err
			return
		}
		id := string(request.ID)
		_, err = fmt.Fprintf(peer, "{\"jsonrpc\":\"2.0\",\"id\":%s,\"method\":\"session/request_permission\",\"params\":{}}\n{\"jsonrpc\":\"2.0\",\"id\":999,\"result\":null}\n{\"jsonrpc\":\"2.0\",\"id\":%s,\"result\":null}\n", id, id)
		if err != nil {
			peerDone <- err
			return
		}
		if !scan.Scan() {
			peerDone <- errors.New("missing reverse reply")
			return
		}
		reply, err := Decode(scan.Bytes())
		if err == nil && string(reply.ID) != id {
			err = errors.New("wrong reverse ID")
		}
		peerDone <- err
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	result, err := c.Call(ctx, "initialize", json.RawMessage(`{"protocolVersion":1}`))
	if err != nil || string(result) != "null" {
		t.Fatalf("null response: %s %v", result, err)
	}
	select {
	case request := <-called:
		if request.Method != "session/request_permission" {
			t.Fatal("wrong reverse method")
		}
	case <-ctx.Done():
		t.Fatal("reverse request not dispatched")
	}
	if err := <-peerDone; err != nil {
		t.Fatal(err)
	}
	c.mu.Lock()
	unknown := c.unknownResponses
	c.mu.Unlock()
	if unknown != 1 {
		t.Fatal("unknown response not accounted")
	}
}

func TestClientSerializesConcurrentCompleteRecords(t *testing.T) {
	c, peer := fixtureClient(t, ClientOptions{})
	go func() {
		scan := bufio.NewScanner(peer)
		for scan.Scan() {
			var r map[string]json.RawMessage
			if json.Unmarshal(scan.Bytes(), &r) != nil {
				return
			}
			fmt.Fprintf(peer, "{\"jsonrpc\":\"2.0\",\"id\":%s,\"result\":{}}\n", r["id"])
		}
	}()
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			if _, err := c.Call(ctx, "fixture", json.RawMessage(`{"text":"你好"}`)); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
}

func TestClientEOFAndUncertainTimeout(t *testing.T) {
	c, peer := fixtureClient(t, ClientOptions{})
	go func() { bufio.NewReader(peer).ReadBytes('\n') }()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	if _, err := c.Call(ctx, "session/prompt", json.RawMessage(`{}`)); !errors.Is(err, ErrOutcomeUnknown) || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("started call timeout: %v", err)
	}
	peer.Close()
	select {
	case <-c.Done():
	case <-time.After(time.Second):
		t.Fatal("EOF not terminal")
	}
	if c.Err() == nil {
		t.Fatal("EOF missing visible cause")
	}
	if err := c.Notify(context.Background(), "session/cancel", json.RawMessage(`{}`)); err == nil {
		t.Fatal("write allowed after loss")
	}
}

func TestClientReaderDoesNotWaitForNotifications(t *testing.T) {
	entered := make(chan struct{})
	release := make(chan struct{})
	order := make(chan string, 2)
	c, peer := fixtureClient(t, ClientOptions{OnNotification: func(ctx context.Context, m Message) {
		if m.Method == "first" {
			close(entered)
			select {
			case <-release:
			case <-ctx.Done():
			}
		}
		order <- m.Method
	}})
	go func() {
		scan := bufio.NewScanner(peer)
		if !scan.Scan() {
			return
		}
		m, _ := Decode(scan.Bytes())
		fmt.Fprintf(peer, "{\"jsonrpc\":\"2.0\",\"method\":\"first\"}\n{\"jsonrpc\":\"2.0\",\"method\":\"second\"}\n{\"jsonrpc\":\"2.0\",\"id\":%s,\"result\":null}\n", m.ID)
	}()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if _, err := c.Call(ctx, "fixture", nil); err != nil {
		t.Fatal(err)
	}
	<-entered
	close(release)
	for _, want := range []string{"first", "second"} {
		select {
		case got := <-order:
			if got != want {
				t.Fatal("notifications reordered")
			}
		case <-ctx.Done():
			t.Fatal("notification lost")
		}
	}
}

func TestClientQueuedCancellationDoesNotClaimUnknown(t *testing.T) {
	c, _ := fixtureClient(t, ClientOptions{})
	first := make(chan error, 1)
	go func() { first <- c.Notify(context.Background(), "blocked", nil) }()
	deadline := time.Now().Add(time.Second)
	for {
		c.mu.Lock()
		held := c.heldBytes
		c.mu.Unlock()
		if held > 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("writer not queued")
		}
		time.Sleep(time.Millisecond)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	_, err := c.Call(ctx, "never-sent", nil)
	if !errors.Is(err, context.DeadlineExceeded) || errors.Is(err, ErrOutcomeUnknown) {
		t.Fatalf("queued cancellation: %v", err)
	}
	c.Close()
	select {
	case <-first:
	case <-time.After(time.Second):
		t.Fatal("blocked writer not released")
	}
	if !errors.Is(c.Err(), ErrClosed) {
		t.Fatal("explicit close reason lost")
	}
}

func TestClientCloseCancelsRequestContext(t *testing.T) {
	entered := make(chan struct{})
	ended := make(chan struct{})
	c, peer := fixtureClient(t, ClientOptions{OnRequest: func(ctx context.Context, m Message) (json.RawMessage, *RPCError) {
		close(entered)
		<-ctx.Done()
		close(ended)
		return nil, nil
	}})
	go fmt.Fprintln(peer, `{"jsonrpc":"2.0","id":0,"method":"fixture"}`)
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("handler missing")
	}
	c.Close()
	select {
	case <-c.Done():
	case <-time.After(time.Second):
		t.Fatal("close blocked")
	}
	select {
	case <-ended:
	case <-time.After(time.Second):
		t.Fatal("handler context not cancelled")
	}
}
