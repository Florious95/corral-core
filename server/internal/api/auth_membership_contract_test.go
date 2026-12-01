package api

import (
	"context"
	"net"
	"net/http"
	"reflect"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/agentmirror/agentmirror/internal/protocol"
	"github.com/coder/websocket"
)

// Net.Pipe keeps HTTP upgrade, websocket framing and server teardown inside
// the same virtual-clock bubble. No real listener or scheduler margin.
type authPipeListener struct {
	incoming chan net.Conn
	done     chan struct{}
}

func (l *authPipeListener) Accept() (net.Conn, error) {
	select {
	case c := <-l.incoming:
		return c, nil
	case <-l.done:
		return nil, net.ErrClosed
	}
}
func (l *authPipeListener) Close() error   { close(l.done); return nil }
func (l *authPipeListener) Addr() net.Addr { return &net.TCPAddr{} }

func TestRepeatedAuthStopsScanningAfterDisconnect(t *testing.T) {
	t.Run("last_disconnect", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			d := &countingDiscoverer{model: testModel()}
			s := NewServer(Options{Token: "test-token", Discoverer: d, GUIDir: t.TempDir(), DisableNotifications: true, ListInterval: time.Second, Log: discardLogger()})
			defer s.Close()
			l := &authPipeListener{make(chan net.Conn), make(chan struct{})}
			h := &http.Server{Handler: s.Handler()}
			go h.Serve(l)
			defer h.Close()

			dial := func() *wsEnv {
				transport := &http.Transport{DialContext: func(context.Context, string, string) (net.Conn, error) {
					client, server := net.Pipe()
					l.incoming <- server
					return client, nil
				}}
				conn, _, err := websocket.Dial(context.Background(), "ws://fixture/ws", &websocket.DialOptions{HTTPClient: &http.Client{Transport: transport}})
				if err != nil {
					t.Fatal(err)
				}
				return &wsEnv{t: t, srv: s, conn: conn}
			}
			auth := func(e *wsEnv) protocol.AuthAck {
				e.sendFrame(&protocol.Auth{Token: "test-token", Capabilities: []string{protocol.ConversationCapability}})
				for {
					if ack, ok := e.readControlDraining().(protocol.AuthAck); ok {
						return ack
					}
				}
			}
			e := dial()
			first, second := auth(e), auth(e)
			time.Sleep(2 * time.Second)
			synctest.Wait()
			live := d.scans.Load()
			if err := e.conn.CloseNow(); err != nil {
				t.Fatal(err)
			}
			synctest.Wait()
			atClose := d.scans.Load()
			time.Sleep(4 * time.Second)
			synctest.Wait()
			if d.scans.Load() != atClose {
				t.Error("discovery ran after last client closed")
			}
			if live < 2 || !first.OK || !slices.Contains(first.Capabilities, protocol.ConversationCapability) || !reflect.DeepEqual(first, second) {
				t.Fatalf("active scans=%d first ack=%+v second ack=%+v", live, first, second)
			}
			before := d.scans.Load()
			next := dial()
			defer next.conn.CloseNow()
			if !auth(next).OK {
				t.Fatal("new client rejected")
			}
			time.Sleep(time.Second)
			synctest.Wait()
			if d.scans.Load() == before {
				t.Error("new client did not wake discovery")
			}
		})
	})
	t.Run("bad_token_after_success", func(t *testing.T) {
		e := startWS(t, Options{Token: "test-token", Discoverer: scriptedDiscoverer{model: testModel()}, DisableNotifications: true})
		e.auth()
		e.sendFrame(&protocol.Auth{Token: "bad-token"})
		for {
			if ack, ok := e.readControlDraining().(protocol.AuthAck); ok {
				if ack.OK {
					t.Fatal("bad token accepted after initial success")
				}
				break
			}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		for {
			_, _, err := e.conn.Read(ctx)
			if err == nil {
				continue
			}
			if websocket.CloseStatus(err) != websocket.StatusPolicyViolation {
				t.Fatalf("after bad token: %v, want policy-violation close", err)
			}
			break
		}
	})
}
