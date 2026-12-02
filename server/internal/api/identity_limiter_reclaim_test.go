package api

import (
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestIdentityQuotaAdmissionContract(t *testing.T) {
	s := NewServer(Options{DiscoverySocketDirs: []string{}, AddressProvider: func() []net.IP { return nil }})
	defer s.Close()
	call := func(method, path, remote string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader("{}"))
		r.RemoteAddr = remote
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, r)
		return w
	}
	limited := func(w *httptest.ResponseRecorder) {
		t.Helper()
		if w.Code != http.StatusTooManyRequests || w.Body.String() != `{"code":"rate_limited"}` {
			t.Fatalf("quota response = %d %s", w.Code, w.Body)
		}
	}
	for i := 0; i < 5; i++ {
		if w := call("GET", "/pair/whoami", "192.0.2.1:1001"); w.Code != http.StatusOK {
			t.Fatalf("whoami %d: %d %s", i+1, w.Code, w.Body)
		}
	}
	limited(call("POST", "/pair/identify", "192.0.2.1:1002"))
	if w := call("GET", "/pair/whoami", "192.0.2.2:1002"); w.Code != http.StatusOK {
		t.Fatalf("independent IP: %d %s", w.Code, w.Body)
	}

	// One logical instant: force maintenance without letting the measured live
	// key expire due to machine load. HTTP sees the seeded key as still live.
	now := time.Now().Add(time.Hour)
	const live = "192.0.2.3"
	for i := 0; i < 5; i++ {
		if !s.identityLimiter.allow(live, now) {
			t.Fatalf("live key: request %d rejected", i+1)
		}
	}
	for i := 0; i <= identityMaxKeys; i++ {
		s.identityLimiter.allow(fmt.Sprintf("other-%d", i), now)
	}
	limited(call("POST", "/pair/identify", live+":1003"))
	if s.identityLimiter.allow(live, now.Add(time.Second-time.Nanosecond)) {
		t.Fatal("quota reopened before one second")
	}
	if !s.identityLimiter.allow(live, now.Add(time.Second)) {
		t.Fatal("quota still exhausted at exactly one second")
	}
}
