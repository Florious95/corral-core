package api

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestIdentifyEmulatorAliasScope(t *testing.T) {
	const (
		local  = "127.0.0.1"
		alias  = "10.0.2.2"
		port   = 8411
		host   = "10.0.2.2:8411"
		hostID = "AAAAAAAAAAAAAAAAAAAAAAAAAA"
		nonce  = "00112233445566778899aabbccddeeff"
		token  = "alias-proof-fixture"
	)
	for _, tc := range []struct {
		name, localIP, dest, host string
		port                      int
	}{
		{"exact", local, alias, host, port},
		{"other_loopback", "127.0.0.2", alias, host, port},
		{"concrete_mismatch", "192.0.2.1", alias, host, port},
		{"wrong_dest", local, "10.0.2.3", host, port},
		{"non_alias_match", local, "192.0.2.10", "192.0.2.10:8411", port},
		{"wrong_host", local, alias, "10.0.2.3:8411", port},
		{"wrong_port", local, alias, "10.0.2.2:8412", port},
		{"missing_host_port", local, alias, alias, port},
		{"zero_host_port", local, alias, "10.0.2.2:0", port},
		{"zero_local_port", local, alias, host, 0},
		{"ipv6_local", "::1", alias, host, port},
		{"ipv6_dest", local, "2001:db8::1", host, port},
		{"mapped_ipv6_dest", local, "::ffff:10.0.2.2", host, port},
		{"mapped_ipv6_host", local, alias, "[::ffff:10.0.2.2]:8411", port},
		{"forwarded_only", local, alias, "localhost:8411", port},
		{"loopback_dest", local, local, "127.0.0.1:8411", port},
		{"unspecified_dest", local, "0.0.0.0", "0.0.0.0:8411", port},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := NewServer(Options{HostID: hostID, Token: token, ListenPort: port, DiscoverySocketDirs: []string{}, AddressProvider: func() []net.IP { return nil }})
			defer s.Close()
			body := `{"v":1,"nonce":"` + nonce + `","dest_ip":"` + tc.dest + `"}`
			r := httptest.NewRequest(http.MethodPost, "/pair/identify", strings.NewReader(body))
			r.Host = tc.host
			r = r.WithContext(context.WithValue(r.Context(), http.LocalAddrContextKey, &net.TCPAddr{IP: net.ParseIP(tc.localIP), Port: tc.port}))
			if tc.name == "forwarded_only" {
				r.Header.Set("Forwarded", `host="`+host+`"`)
				r.Header.Set("X-Forwarded-Host", host)
			}
			w := httptest.NewRecorder()
			s.Handler().ServeHTTP(w, r)
			if tc.name != "exact" {
				if w.Code != http.StatusBadRequest || w.Body.String() != `{"code":"bad_dest"}` {
					t.Fatalf("mismatch: status=%d body=%s, want 400 bad_dest", w.Code, w.Body)
				}
				return
			}
			if w.Code != http.StatusOK {
				t.Fatalf("exact: status = %d body=%s, want 200", w.Code, w.Body)
			}
			var proof identifyResponse
			if err := json.Unmarshal(w.Body.Bytes(), &proof); err != nil {
				t.Fatal(err)
			}
			mac := hmac.New(sha256.New, []byte(token))
			mac.Write([]byte(strings.Join([]string{"agentmirror-identify-v1", hostID, nonce, alias, "8411"}, "\x1f")))
			if proof.Version != 1 || proof.HostID != hostID || proof.Bound != host || proof.MAC != hex.EncodeToString(mac.Sum(nil)) {
				t.Fatalf("wrong alias-bound proof: %+v", proof)
			}
		})
	}
}
