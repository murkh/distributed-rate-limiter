package limiter

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

func TestAllow(t *testing.T) {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "localhost:6379"
	}
	ctx := context.Background()
	rdb := redis.NewClient(&redis.Options{Addr: addr})
	defer rdb.Close()
	if err := rdb.Ping(ctx).Err(); err != nil {
		t.Skipf("redis unavailable at %s: %v", addr, err)
	}
	t.Cleanup(func() {
		rdb.Del(ctx, "rl:test-a", "rl:test-b", "rlsw:test-a", "rlsw:test-b")
	})
	rdb.Del(ctx, "rl:test-a", "rl:test-b", "rlsw:test-a", "rlsw:test-b")

	t.Run("token bucket", func(t *testing.T) { assertLimitsBurstOfTwo(t, ctx, NewTokenBucket(rdb, 1, 2)) })
	t.Run("sliding window", func(t *testing.T) { assertLimitsBurstOfTwo(t, ctx, NewSlidingWindow(rdb, 2, time.Second)) })
}

func assertLimitsBurstOfTwo(t *testing.T, ctx context.Context, l Limiter) {
	isAllowed := func(key string) bool {
		allowed, err := l.Allow(ctx, key)
		if err != nil {
			t.Fatal(err)
		}
		return allowed
	}

	if !isAllowed("test-a") || !isAllowed("test-a") {
		t.Fatal("burst of 2 should pass")
	}
	if isAllowed("test-a") {
		t.Fatal("third request should be limited")
	}
	if !isAllowed("test-b") {
		t.Fatal("keys must be independent")
	}
	time.Sleep(1100 * time.Millisecond)
	if !isAllowed("test-a") {
		t.Fatal("token should refill after 1s")
	}
}
