package main

import (
	"log"
	"net/http"
	"time"

	"github.com/murkh/distributed-rate-limiter/limiter"
	"github.com/murkh/distributed-rate-limiter/middleware"
	"github.com/redis/go-redis/v9"
)

const (
	tokensPerSecond = 5
	burstSize       = 10

	windowLimit = 10
	windowSize  = 2 * time.Second
)

func main() {
	cfg := LoadConfig()
	rdb := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr})

	app := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok\n"))
	})
	http.Handle("/", middleware.RateLimit(newLimiter(cfg, rdb), app))

	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func newLimiter(cfg Config, rdb *redis.Client) limiter.Limiter {
	if cfg.Algorithm == "sliding_window" {
		return limiter.NewSlidingWindow(rdb, windowLimit, windowSize)
	}
	return limiter.NewTokenBucket(rdb, tokensPerSecond, burstSize)
}
