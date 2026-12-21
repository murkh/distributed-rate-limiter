package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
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

	shutdownTimeout = 5 * time.Second
)

func main() {
	cfg := LoadConfig()
	rdb := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr})
	defer rdb.Close()

	mux := http.NewServeMux()
	app := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok\n"))
	})
	mux.Handle("/", middleware.RateLimit(newLimiter(cfg, rdb), app))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	srv := newServer(":8080", mux)
	log.Println("listening on :8080")
	if err := runServer(ctx, srv); err != nil {
		log.Fatal(err)
	}
}

func newLimiter(cfg Config, rdb *redis.Client) limiter.Limiter {
	switch cfg.Algorithm {
	case "", "token_bucket":
		return limiter.NewTokenBucket(rdb, tokensPerSecond, burstSize)
	case "sliding_window":
		return limiter.NewSlidingWindow(rdb, windowLimit, windowSize)
	default:
		log.Fatalf("unknown algorithm %q", cfg.Algorithm)
		return nil
	}
}

func newServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}

func runServer(ctx context.Context, srv *http.Server) error {
	errCh := make(chan error, 1)
	go func() {
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	}
}
