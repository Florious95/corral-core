package cursoracp

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"testing"
	"testing/synctest"
)

func TestFlushFixedPrefixAndIndependentWaiter(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, b := net.Pipe()
		defer b.Close()
		oldGate, newGate := make(chan struct{}), make(chan struct{})
		oldEntered, newEntered := make(chan struct{}), make(chan struct{})
		c, err := NewClient(a, ClientOptions{OnNotification: func(ctx context.Context, m Message) {
			if m.Method == "old" {
				close(oldEntered)
				<-oldGate
			} else {
				close(newEntered)
				<-newGate
			}
		}})
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		go func() {
			scan := bufio.NewScanner(b)
			first := true
			for scan.Scan() {
				request, _ := Decode(scan.Bytes())
				if first {
					fmt.Fprintln(b, `{"jsonrpc":"2.0","method":"old"}`)
					first = false
				} else {
					fmt.Fprintln(b, `{"jsonrpc":"2.0","method":"new"}`)
				}
				fmt.Fprintf(b, "{\"jsonrpc\":\"2.0\",\"id\":%s,\"result\":null}\n", request.ID)
			}
		}()
		if _, err := c.Call(context.Background(), "first", nil); err != nil {
			t.Fatal(err)
		}
		<-oldEntered
		firstFlush := make(chan error, 1)
		go func() { firstFlush <- c.FlushNotifications(context.Background()) }()
		synctest.Wait()
		if _, err := c.Call(context.Background(), "second", nil); err != nil {
			t.Fatal(err)
		}
		secondFlush := make(chan error, 1)
		go func() { secondFlush <- c.FlushNotifications(context.Background()) }()
		synctest.Wait()
		close(oldGate)
		<-newEntered
		synctest.Wait()
		select {
		case err := <-firstFlush:
			if err != nil {
				t.Fatal(err)
			}
		default:
			t.Fatal("later notification extended captured prefix")
		}
		select {
		case <-secondFlush:
			t.Fatal("new target completed before its callback")
		default:
		}
		ctx, cancel := context.WithCancel(context.Background())
		cancelled := make(chan error, 1)
		go func() { cancelled <- c.FlushNotifications(ctx) }()
		synctest.Wait()
		cancel()
		if err := <-cancelled; !errors.Is(err, context.Canceled) || errors.Is(err, ErrOutcomeUnknown) {
			t.Fatal("flush cancellation altered native execution semantics")
		}
		if c.Err() != nil {
			t.Fatal("cancelled waiter closed the client")
		}
		close(newGate)
		if err := <-secondFlush; err != nil {
			t.Fatal(err)
		}
		c.Close()
		if err := c.FlushNotifications(context.Background()); err != nil {
			t.Fatal("completed prefix did not survive Close")
		}
	})
}

func TestFlushCloseDoesNotPretendDiscardedPrefixCompleted(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, b := net.Pipe()
		defer b.Close()
		gate := make(chan struct{})
		entered := make(chan struct{})
		c, err := NewClient(a, ClientOptions{OnNotification: func(context.Context, Message) { close(entered); <-gate }})
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		go func() { fmt.Fprintln(b, `{"jsonrpc":"2.0","method":"fixture","params":{}}`) }()
		<-entered
		flushed := make(chan error, 1)
		go func() { flushed <- c.FlushNotifications(context.Background()) }()
		synctest.Wait()
		c.Close()
		if err := <-flushed; !errors.Is(err, ErrClosed) {
			t.Fatalf("unprocessed Close prefix: %v", err)
		}
		close(gate)
		synctest.Wait()
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if err := c.FlushNotifications(ctx); !errors.Is(err, context.Canceled) {
			t.Fatal("entry cancellation ignored")
		}
	})
}

func TestReverseCallbackConflictReturnsInternalError(t *testing.T) {
	c, peer := fixtureClient(t, ClientOptions{OnRequest: func(context.Context, Message) (json.RawMessage, *RPCError) {
		return json.RawMessage(`{}`), &RPCError{Code: 1, Message: "must not leak"}
	}})
	defer c.Close()
	go fmt.Fprintln(peer, `{"jsonrpc":"2.0","id":0,"method":"fixture"}`)
	line, err := bufio.NewReader(peer).ReadBytes('\n')
	if err != nil {
		t.Fatal(err)
	}
	response, err := Decode(line)
	if err != nil || response.Error == nil || response.Error.Code != -32603 {
		t.Fatal("conflicting reverse results were not rejected")
	}
}
