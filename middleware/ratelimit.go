package middleware

import (
	"context"
	"log"
	"net"
	"net/http"
	"time"

	"github.com/murkh/distributed-rate-limiter/limiter"
)

const (
	defaultLimiterTimeout = 100 * time.Millisecond
	retryAfterSeconds     = "1"
)

func RateLimit(l limiter.Limiter, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		allowed, err := allowWithinTimeout(r.Context(), l, clientIP(r))
		if err != nil {
			log.Printf("limiter error, failing open: %v", err)
		} else if !allowed {
			writeTooManyRequests(w)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func allowWithinTimeout(ctx context.Context, l limiter.Limiter, key string) (bool, error) {
	timeoutCtx, cancel := context.WithTimeout(ctx, defaultLimiterTimeout)
	defer cancel()
	return l.Allow(timeoutCtx, key)
}

func writeTooManyRequests(w http.ResponseWriter) {
	w.Header().Set("Retry-After", retryAfterSeconds)
	http.Error(w, "rate limited", http.StatusTooManyRequests)
}

func clientIP(r *http.Request) string {
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return ip
}
