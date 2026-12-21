package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type stubLimiter struct {
	allowed bool
	err     error
	lastKey string
}

func (s *stubLimiter) Allow(_ context.Context, key string) (bool, error) {
	s.lastKey = key
	return s.allowed, s.err
}

func TestRateLimit(t *testing.T) {
	tests := []struct {
		name           string
		limiter        *stubLimiter
		remoteAddr     string
		wantStatus     int
		wantNextCalled bool
		wantRetryAfter string
		wantKey        string
	}{
		{
			name:           "allows request",
			limiter:        &stubLimiter{allowed: true},
			remoteAddr:     "192.0.2.1:1234",
			wantStatus:     http.StatusOK,
			wantNextCalled: true,
			wantKey:        "192.0.2.1",
		},
		{
			name:           "denies request with Retry-After",
			limiter:        &stubLimiter{allowed: false},
			remoteAddr:     "192.0.2.2:5678",
			wantStatus:     http.StatusTooManyRequests,
			wantNextCalled: false,
			wantRetryAfter: "1",
			wantKey:        "192.0.2.2",
		},
		{
			name:           "fails open on limiter error",
			limiter:        &stubLimiter{err: errors.New("redis down")},
			remoteAddr:     "192.0.2.3:9999",
			wantStatus:     http.StatusOK,
			wantNextCalled: true,
			wantKey:        "192.0.2.3",
		},
		{
			name:           "falls back to raw RemoteAddr without port",
			limiter:        &stubLimiter{allowed: true},
			remoteAddr:     "192.0.2.4",
			wantStatus:     http.StatusOK,
			wantNextCalled: true,
			wantKey:        "192.0.2.4",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			nextCalled := false
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				nextCalled = true
				w.WriteHeader(http.StatusOK)
			})

			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.RemoteAddr = tc.remoteAddr
			rec := httptest.NewRecorder()

			RateLimit(tc.limiter, next).ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tc.wantStatus)
			}
			if nextCalled != tc.wantNextCalled {
				t.Fatalf("nextCalled = %v, want %v", nextCalled, tc.wantNextCalled)
			}
			if got := rec.Header().Get("Retry-After"); got != tc.wantRetryAfter {
				t.Fatalf("Retry-After = %q, want %q", got, tc.wantRetryAfter)
			}
			if tc.limiter.lastKey != tc.wantKey {
				t.Fatalf("key = %q, want %q", tc.limiter.lastKey, tc.wantKey)
			}
		})
	}
}
