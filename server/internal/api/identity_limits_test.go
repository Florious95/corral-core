package api

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestIdentityRateLimitIsPerIPAndShared(t *testing.T) {
	s := NewServer(Options{HostID: "AAAAAAAAAAAAAAAAAAAAAAAAAA", Token: "token"})
	defer s.Close()
	for i := 0; i < identityRate; i++ {
		r := httptest.NewRequest(http.MethodGet, "/pair/whoami", nil)
		r.RemoteAddr = "192.0.2.20:40000"
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, r)
		if w.Code != http.StatusOK {
			t.Fatalf("request %d status = %d", i, w.Code)
		}
	}
	r := httptest.NewRequest(http.MethodPost, "/pair/identify", strings.NewReader(`{}`))
	r.RemoteAddr = "192.0.2.20:40001"
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, r)
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("shared rate status = %d", w.Code)
	}
}

func TestIdentifyRejectsBodyOverOneKiB(t *testing.T) {
	s := NewServer(Options{HostID: "AAAAAAAAAAAAAAAAAAAAAAAAAA", Token: "token", DiscoverySocketDirs: []string{}})
	defer s.Close()
	body := `{"v":1,"nonce":"` + strings.Repeat("a", 32) + `","dest_ip":"192.0.2.1"}`
	for _, size := range []int{1024, 1025} {
		r := httptest.NewRequest(http.MethodPost, "/pair/identify", strings.NewReader(body+strings.Repeat(" ", size-len(body))))
		r = r.WithContext(context.WithValue(r.Context(), http.LocalAddrContextKey, &net.TCPAddr{IP: net.ParseIP("192.0.2.1"), Port: 8001}))
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, r)
		if size == 1024 && (w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"bound":"192.0.2.1:8001"`)) {
			t.Fatalf("1024-byte identify: status=%d body=%s", w.Code, w.Body)
		}
		if size == 1025 && (w.Code != http.StatusBadRequest || w.Body.String() != `{"code":"bad_request"}`) {
			t.Fatalf("1025-byte identify: status=%d body=%s", w.Code, w.Body)
		}
	}
}
