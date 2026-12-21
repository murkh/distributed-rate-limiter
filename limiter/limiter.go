// Package limiter implements a Redis-backed token-bucket rate limiter keyed by client.
package limiter

import (
	"context"
	"crypto/rand"
	"time"

	"github.com/redis/go-redis/v9"
)

// Refill and consume atomically. Uses Redis TIME so every instance shares one clock.
// KEYS[1]=bucket key, ARGV[1]=rate (tokens/s), ARGV[2]=burst. Returns 1 if allowed.
var script = redis.NewScript(`
local rate  = tonumber(ARGV[1])
local burst = tonumber(ARGV[2])
local t     = redis.call('TIME')
local now   = tonumber(t[1]) * 1000 + math.floor(tonumber(t[2]) / 1000)

local s      = redis.call('HMGET', KEYS[1], 'tokens', 'last')
local tokens = tonumber(s[1]) or burst
local last   = tonumber(s[2]) or now

tokens = math.min(burst, tokens + (now - last) / 1000 * rate)
local allowed = 0
if tokens >= 1 then
  tokens = tokens - 1
  allowed = 1
end

redis.call('HSET', KEYS[1], 'tokens', tostring(tokens), 'last', now)
redis.call('PEXPIRE', KEYS[1], math.ceil(burst / rate * 1000) + 1000)
return allowed
`)

// Limiter allows `rate` requests per second per key, bursting up to `burst`.
type Limiter struct {
	rdb   *redis.Client
	rate  float64
	burst float64
}

func New(rdb *redis.Client, rate, burst float64) *Limiter {
	return &Limiter{rdb: rdb, rate: rate, burst: burst}
}

// Allow reports whether a request for key may proceed, consuming one token if so.
func (l *Limiter) Allow(ctx context.Context, key string) (bool, error) {
	n, err := script.Run(ctx, l.rdb, []string{"rl:" + key}, l.rate, l.burst).Int()
	return n == 1, err
}

// Sliding window log: a sorted set of request timestamps (µs) per key.
// KEYS[1]=log key, ARGV[1]=limit, ARGV[2]=window (µs), ARGV[3]=unique member. Returns 1 if allowed.
var windowScript = redis.NewScript(`
local limit  = tonumber(ARGV[1])
local window = tonumber(ARGV[2])
local t      = redis.call('TIME')
local now    = tonumber(t[1]) * 1000000 + tonumber(t[2])

redis.call('ZREMRANGEBYSCORE', KEYS[1], '-inf', now - window)
if redis.call('ZCARD', KEYS[1]) >= limit then
  return 0
end
redis.call('ZADD', KEYS[1], now, ARGV[3])
redis.call('PEXPIRE', KEYS[1], math.ceil(window / 1000) + 1000)
return 1
`)

// SlidingWindow allows at most `limit` requests per key in any trailing `window`.
// ponytail: exact log, memory O(limit) per key; switch to a two-counter approximation if limits get large.
type SlidingWindow struct {
	rdb    *redis.Client
	limit  int
	window time.Duration
}

func NewSlidingWindow(rdb *redis.Client, limit int, window time.Duration) *SlidingWindow {
	return &SlidingWindow{rdb: rdb, limit: limit, window: window}
}

// Allow reports whether a request for key may proceed, recording it if so.
func (s *SlidingWindow) Allow(ctx context.Context, key string) (bool, error) {
	n, err := windowScript.Run(ctx, s.rdb, []string{"rlsw:" + key},
		s.limit, s.window.Microseconds(), rand.Text()).Int()
	return n == 1, err
}
