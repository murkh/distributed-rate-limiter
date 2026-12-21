package limiter

import (
	"context"
	"crypto/rand"
	_ "embed"
	"time"

	"github.com/redis/go-redis/v9"
)

const slidingWindowKeyPrefix = "rlsw:"

//go:embed sliding_window.lua
var slidingWindowLua string
var slidingWindowScript = redis.NewScript(slidingWindowLua)

// ponytail: exact log, memory O(limit) per key; switch to a two-counter approximation if limits get large.
type SlidingWindow struct {
	redis  *redis.Client
	limit  int
	window time.Duration
}

func NewSlidingWindow(client *redis.Client, limit int, window time.Duration) *SlidingWindow {
	if limit <= 0 {
		panic("limiter: limit must be positive")
	}
	if window <= 0 {
		panic("limiter: window must be positive")
	}
	return &SlidingWindow{redis: client, limit: limit, window: window}
}

func (w *SlidingWindow) Allow(ctx context.Context, key string) (bool, error) {
	keys := []string{slidingWindowKeyPrefix + key}
	requestID := rand.Text()
	return slidingWindowScript.Run(ctx, w.redis, keys, w.limit, w.window.Microseconds(), requestID).Bool()
}
