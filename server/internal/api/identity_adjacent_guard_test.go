package api

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestIdentifyAdjacentGuard(t *testing.T) {
	const (
		hostID = "AAAAAAAAAAAAAAAAAAAAAAAAAA"
		nonce  = "00112233445566778899aabbccddeeff"
		// Independent HMAC-SHA256 vector for token adjacent-test and this alias tuple.
		success = `{"v":1,"host_id":"AAAAAAAAAAAAAAAAAAAAAAAAAA","name":"guard","bound":"10.0.2.2:8411","mac":"f9383d3efe629f4e5d1cd2eb6544766917dfea8ac544f8a82ee6d7d6b4eb6bf1"}`
	)
	for _, tc := range []struct {
		name, host, id, nonce string
		status                int
		body                  string
	}{
		{"wildcard_wrong_port", "10.0.2.2:8412", hostID, nonce, 400, `{"code":"bad_dest"}`},
		{"wildcard_portless_host", "10.0.2.2", hostID, nonce, 200, success},
		{"unknown_host", "10.0.2.2:8411", "BBBBBBBBBBBBBBBBBBBBBBBBBB", nonce, 400, `{"code":"unknown_host"}`},
		{"uppercase_nonce", "10.0.2.2:8411", hostID, strings.ToUpper(nonce), 400, `{"code":"bad_nonce"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := NewServer(Options{HostID: hostID, HostName: "guard", Token: "adjacent-test", ListenPort: 8411, DiscoverySocketDirs: []string{}, AddressProvider: func() []net.IP { return nil }})
			defer s.Close()
			payload := `{"v":1,"nonce":"` + tc.nonce + `","host_id":"` + tc.id + `","dest_ip":"10.0.2.2"}`
			r := httptest.NewRequest(http.MethodPost, "/pair/identify", strings.NewReader(payload))
			r.Host = tc.host
			r = r.WithContext(context.WithValue(r.Context(), http.LocalAddrContextKey, &net.TCPAddr{IP: net.IPv4zero, Port: 8411}))
			w := httptest.NewRecorder()
			s.Handler().ServeHTTP(w, r)
			if w.Code != tc.status || w.Body.String() != tc.body {
				t.Fatalf("status=%d body=%s, want %d %s", w.Code, w.Body, tc.status, tc.body)
			}
		})
	}
}
