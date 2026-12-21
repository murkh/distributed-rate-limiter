# distributed-rate-limiter

A Redis-backed distributed HTTP rate limiter in Go (`github.com/murkh/distributed-rate-limiter`) using atomic Lua scripts, supporting Token Bucket and Sliding Window Log algorithms with fail-open `net/http` middleware.

## Features

- **Atomic Redis-backed algorithms** via embedded Lua scripts (`go:embed`):
  - **Token Bucket** (`token_bucket`, default): configurable refill rate and burst capacity (`rl:<key>`).
  - **Sliding Window Log** (`sliding_window`): exact request log with `O(limit)` memory per key (`rlsw:<key>`).
- **Fail-open HTTP middleware**: 100ms per-request limiter timeout, keys by client IP (`r.RemoteAddr`), returns `429 Too Many Requests` with `Retry-After: 1` when limited, and fails open on Redis or limiter errors.
- **Production-ready server**: graceful shutdown on `SIGINT`/`SIGTERM` (5s timeout), configured HTTP timeouts, and a multi-stage distroless Docker image (`gcr.io/distroless/static:nonroot`).

## Project Structure

```text
.
├── cmd/server/          # HTTP server entrypoint (main.go) and config loader (config.go)
├── limiter/             # Limiter interface, TokenBucket & SlidingWindow, Lua scripts, tests
├── middleware/          # RateLimit net/http middleware and unit tests
├── Dockerfile           # Multi-stage distroless build
├── docker-compose.yml   # Redis 7 + app stack
└── .env.example         # Example environment variables
```

## Prerequisites

- Go `1.26.3`+
- Redis 7+ (or Docker & Docker Compose)

## Quick Start

### Docker Compose

```bash
docker compose up --build
```

To use the sliding window algorithm instead of the default token bucket:

```bash
ALGORITHM=sliding_window docker compose up --build
```

### Local Development

1. Start Redis (e.g., `docker compose up -d redis` or a local `redis-server`).
2. Optionally copy `.env.example` to `.env` (real environment variables take precedence).
3. Run the server:

```bash
go run ./cmd/server
```

### Verify

```bash
curl -i http://localhost:8080/
```

Allowed requests return `200 OK` with `ok`. Exceeding the limit returns `429 Too Many Requests` with `Retry-After: 1`.

## Configuration

| Variable | Default | Description |
| :--- | :--- | :--- |
| `REDIS_ADDR` | `localhost:6379` | Redis server address |
| `ALGORITHM` | `token_bucket` | Rate-limiting algorithm: `token_bucket` or `sliding_window` |

Built-in server defaults in `cmd/server/main.go` and `middleware/ratelimit.go`:

- **Listen address**: `:8080`
- **Token Bucket**: `5` tokens/sec, burst `10`
- **Sliding Window**: `10` requests per `2s`
- **Middleware timeout**: `100ms`, `Retry-After: 1`

## Library Usage

```go
package main

import (
	"net/http"
	"time"

	"github.com/murkh/distributed-rate-limiter/limiter"
	"github.com/murkh/distributed-rate-limiter/middleware"
	"github.com/redis/go-redis/v9"
)

func main() {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	defer rdb.Close()

	// Token Bucket: 5 tokens/sec, burst of 10
	l := limiter.NewTokenBucket(rdb, 5, 10)
	// Or Sliding Window: 10 requests per 2s
	// l := limiter.NewSlidingWindow(rdb, 10, 2*time.Second)
	_ = time.Second

	mux := http.NewServeMux()
	mux.Handle("/", middleware.RateLimit(l, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok\n"))
	})))

	http.ListenAndServe(":8080", mux)
}
```

## Testing

```bash
go test ./...
```

- `middleware` unit tests run without Redis.
- `limiter` integration tests connect to `REDIS_ADDR` (default `localhost:6379`) and automatically skip if Redis is unavailable.
