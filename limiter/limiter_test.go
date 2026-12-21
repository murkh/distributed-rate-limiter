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
	if err := rdb.Ping(ctx).Err(); err != nil {
		t.Skipf("redis unavailable at %s: %v", addr, err)
	}
	rdb.Del(ctx, "rl:test-a", "rl:test-b", "rlsw:test-a", "rlsw:test-b")

	// Token bucket rate=1 burst=2 and sliding window 2 per 1s behave the same here.
	t.Run("token bucket", func(t *testing.T) { check(t, ctx, New(rdb, 1, 2).Allow) })
	t.Run("sliding window", func(t *testing.T) { check(t, ctx, NewSlidingWindow(rdb, 2, time.Second).Allow) })
}

func check(t *testing.T, ctx context.Context, fn func(context.Context, string) (bool, error)) {
	allow := func(k string) bool {
		ok, err := fn(ctx, k)
		if err != nil {
			t.Fatal(err)
		}
		return ok
	}

	if !allow("test-a") || !allow("test-a") {
		t.Fatal("burst of 2 should pass")
	}
	if allow("test-a") {
		t.Fatal("third request should be limited")
	}
	if !allow("test-b") {
		t.Fatal("keys must be independent")
	}
	time.Sleep(1100 * time.Millisecond)
	if !allow("test-a") {
		t.Fatal("token should refill after 1s")
	}
}
