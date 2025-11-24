// backend/tests/rate_limit_test.go
package tests

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"backend/internal/middleware"
)

func TestRateLimitMiddleware(t *testing.T) {
	rl := middleware.NewRateLimiter(1, 2) // 1 req/sec, burst 2

	// dummy handler always returns 200
	handler := middleware.RateLimitMiddleware(rl)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// First 2 requests should pass
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest("GET", "/test", nil)
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rr.Code)
		}
	}

	// 3rd request should be blocked (429)
	req3 := httptest.NewRequest("GET", "/test", nil)
	rr3 := httptest.NewRecorder()
	handler.ServeHTTP(rr3, req3)
	if rr3.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 Too Many Requests, got %d", rr3.Code)
	}
	t.Logf("rate limit rejection: %s", rr3.Body.String())
}
