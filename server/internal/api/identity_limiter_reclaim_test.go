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

// White-box post-change lock: HTTP admission cannot reveal storage held by
// idle keys. Seed and advance the limiter exclusively through allow.
func TestIdentityQuotaReclaimsOnlyExpiredBuckets(t *testing.T) {
	l := newIdentityRateLimiter()
	t0 := time.Unix(100, 0)
	t1 := t0.Add(3 * time.Second / 4)
	after := t0.Add(5 * time.Second / 4)
	const full = "full"
	admit := func(key string, at time.Time) {
		t.Helper()
		if !l.allow(key, at) {
			t.Fatalf("setup: %q rejected at %v", key, at)
		}
	}
	for i := 0; i <= identityMaxKeys; i++ {
		admit(fmt.Sprintf("expired-%d", i), t0)
	}
	admit("mixed", t0)
	admit("mixed", t1)
	admit("single", t1)
	for i := 0; i < 5; i++ {
		admit(full, t1)
	}
	admit("trigger", after)
	for key, want := range map[string]int{full: 5, "single": 1, "mixed": 1} {
		kept := 0
		for _, at := range l.seen[key] {
			if at.Equal(t1) {
				kept++
			}
		}
		if kept != want {
			t.Fatalf("live history for %q = %v; want %d live admissions at %v", key, l.seen[key], want, t1)
		}
	}
	if l.allow(full, after) || l.allow(full, t1.Add(time.Second-time.Nanosecond)) {
		t.Fatal("sixth admission succeeded before expiry")
	}
	admit(full, t1.Add(time.Second))
	// Allow an amortized sweep several windows, not a specific nextSweep value.
	for i := 1; i <= 3; i++ {
		admit("trigger", after.Add(time.Duration(i)*time.Second))
	}
	for i := 0; i <= identityMaxKeys; i++ {
		key := fmt.Sprintf("expired-%d", i)
		if _, present := l.seen[key]; present {
			t.Fatalf("expired bucket %q remains after maintenance", key)
		}
	}

	// Threshold pressure with no expired entries must not evict even one key.
	burst := after.Add(10 * time.Second)
	for i := 0; i <= identityMaxKeys; i++ {
		admit(fmt.Sprintf("live-%d", i), burst)
	}
	for i := 0; i <= identityMaxKeys; i++ {
		key := fmt.Sprintf("live-%d", i)
		if got := l.seen[key]; len(got) != 1 || !got[0].Equal(burst) {
			t.Fatalf("over-threshold live key %q lost its history: %v", key, got)
		}
	}
}
