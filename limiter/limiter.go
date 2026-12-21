// Package limiter implements Redis-backed rate limiters keyed by client.
package limiter

import "context"

type Limiter interface {
	Allow(ctx context.Context, key string) (bool, error)
}
