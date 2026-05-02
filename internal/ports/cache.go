package ports

import "context"

// CachePort abstracts caching (e.g. Redis) for use cases that need it.
type CachePort interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key string, value string, ttlSeconds int) error
	Delete(ctx context.Context, key string) error
}
