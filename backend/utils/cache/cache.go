// Package cache abstracts a simple string key-value store with TTL, used
// to cache expensive search results (Milestone 12).
package cache

import (
	"context"
	"time"
)

type Cache interface {
	Get(ctx context.Context, key string) (value string, found bool, err error)
	Set(ctx context.Context, key, value string, ttl time.Duration) error
}
