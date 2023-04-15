package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRateLimiter_Allow(t *testing.T) {
	rl := NewRateLimiter(10, 5) // 10 rps, burst of 5
	defer rl.Reset()

	// First 5 should be allowed (burst)
	for i := 0; i < 5; i++ {
		if !rl.Allow("test-ip") {
			t.Errorf("request %d should be allowed", i)
		}
	}

	// 6th should be denied
	if rl.Allow("test-ip") {
		t.Error("6th request should be denied")
	}
}

func TestRateLimiter_DifferentKeys(t *testing.T) {
	rl := NewRateLimiter(10, 2)
	defer rl.Reset()

	// Exhaust ip1
	rl.Allow("ip1")
	rl.Allow("ip1")
	if rl.Allow("ip1") {
		t.Error("ip1 should be exhausted")
	}

	// ip2 should still have tokens
	if !rl.Allow("ip2") {
		t.Error("ip2 should be allowed")
	}
}

func TestRateLimiter_Remaining(t *testing.T) {
	rl := NewRateLimiter(10, 5)
	defer rl.Reset()

	remaining := rl.Remaining("new-ip")
	if remaining != 5 {
		t.Errorf("expected 5 remaining for new IP, got %d", remaining)
	}

	rl.Allow("new-ip")
	remaining = rl.Remaining("new-ip")
	if remaining != 4 {
		t.Errorf("expected 4 remaining after 1 request, got %d", remaining)
	}
}

func TestRateLimiter_BucketCount(t *testing.T) {
	rl := NewRateLimiter(10, 5)
	defer rl.Reset()

	rl.Allow("ip1")
	rl.Allow("ip2")
	rl.Allow("ip3")

	if rl.BucketCount() != 3 {
		t.Errorf("expected 3 buckets, got %d", rl.BucketCount())
	}
}

func TestRateLimiter_Reset(t *testing.T) {
	rl := NewRateLimiter(10, 5)
	rl.Allow("ip1")
	rl.Reset()

	if rl.BucketCount() != 0 {
		t.Errorf("expected 0 buckets after reset, got %d", rl.BucketCount())
	}
}

func TestRateLimitMiddleware(t *testing.T) {
	rl := NewRateLimiter(10, 2)
	defer rl.Reset()

	handler := RateLimitMiddleware(rl)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// First 2 should pass
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest("GET", "/test", nil)
		req.RemoteAddr = "1.2.3.4:1234"
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)
		if rr.Code != http.StatusOK {
			t.Errorf("request %d: expected 200, got %d", i, rr.Code)
		}
	}

	// 3rd should be rate limited
	req := httptest.NewRequest("GET", "/test", nil)
	req.RemoteAddr = "1.2.3.4:1234"
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusTooManyRequests {
		t.Errorf("expected 429, got %d", rr.Code)
	}
}

func TestRateLimitMiddleware_XForwardedFor(t *testing.T) {
	rl := NewRateLimiter(10, 1)
	defer rl.Reset()

	handler := RateLimitMiddleware(rl)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("X-Forwarded-For", "5.6.7.8, 1.2.3.4")
	req.RemoteAddr = "127.0.0.1:9999"
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rr.Code)
	}

	// Same XFF IP should be rate limited
	rr2 := httptest.NewRecorder()
	handler.ServeHTTP(rr2, req)
	if rr2.Code != http.StatusTooManyRequests {
		t.Errorf("expected 429 for same XFF IP, got %d", rr2.Code)
	}
}

func TestExtractIP(t *testing.T) {
	tests := []struct {
		remoteAddr string
		xff        string
		want       string
	}{
		{"1.2.3.4:1234", "", "1.2.3.4"},
		{"1.2.3.4:1234", "5.6.7.8", "5.6.7.8"},
		{"1.2.3.4:1234", "5.6.7.8, 9.10.11.12", "5.6.7.8"},
	}

	for _, tt := range tests {
		req := httptest.NewRequest("GET", "/", nil)
		req.RemoteAddr = tt.remoteAddr
		if tt.xff != "" {
			req.Header.Set("X-Forwarded-For", tt.xff)
		}
		got := extractIP(req)
		if got != tt.want {
			t.Errorf("extractIP(%q, xff=%q) = %q, want %q", tt.remoteAddr, tt.xff, got, tt.want)
		}
	}
}

func TestRateLimiter_DefaultValues(t *testing.T) {
	rl := NewRateLimiter(0, 0) // should default
	defer rl.Reset()

	// Should have burst of 20
	for i := 0; i < 20; i++ {
		if !rl.Allow("test") {
			t.Errorf("request %d should be allowed with default burst", i)
		}
	}
}