package main

import (
	"log"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/murkh/distributed-rate-limiter/limiter"
	"github.com/redis/go-redis/v9"
)

func main() {
	_ = godotenv.Load() // optional .env; real env vars take precedence
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "localhost:6379"
	}
	rdb := redis.NewClient(&redis.Options{Addr: addr})

	allow := limiter.New(rdb, 5, 10).Allow
	if os.Getenv("ALGORITHM") == "sliding_window" {
		allow = limiter.NewSlidingWindow(rdb, 10, 2*time.Second).Allow
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		ip, _, _ := net.SplitHostPort(r.RemoteAddr)
		ok, err := allow(r.Context(), ip)
		if err != nil {
			log.Printf("limiter error, failing open: %v", err)
		} else if !ok {
			http.Error(w, "rate limited", http.StatusTooManyRequests)
			return
		}
		w.Write([]byte("ok\n"))
	})

	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
