package limiter

import (
	"context"
	_ "embed"

	"github.com/redis/go-redis/v9"
)

const tokenBucketKeyPrefix = "rl:"

//go:embed token_bucket.lua
var tokenBucketLua string
var tokenBucketScript = redis.NewScript(tokenBucketLua)

type TokenBucket struct {
	redis           *redis.Client
	refillPerSecond float64
	capacity        float64
}

func NewTokenBucket(client *redis.Client, refillPerSecond, capacity float64) *TokenBucket {
	if refillPerSecond <= 0 {
		panic("limiter: refillPerSecond must be positive")
	}
	if capacity <= 0 {
		panic("limiter: capacity must be positive")
	}
	return &TokenBucket{redis: client, refillPerSecond: refillPerSecond, capacity: capacity}
}

func (b *TokenBucket) Allow(ctx context.Context, key string) (bool, error) {
	keys := []string{tokenBucketKeyPrefix + key}
	return tokenBucketScript.Run(ctx, b.redis, keys, b.refillPerSecond, b.capacity).Bool()
}
