package rediscache

import (
	"context"
	"fmt"
	"time"

	"go-hexa/config"
	"go-hexa/internal/ports"

	"github.com/redis/go-redis/v9"
)

// Client wraps go-redis and implements ports.CachePort.
type Client struct {
	rdb *redis.Client
}

// New connects to Redis from config.
func New(cfg config.Redis) (*Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		return nil, fmt.Errorf("redis ping: %w", err)
	}
	return &Client{rdb: rdb}, nil
}

var _ ports.CachePort = (*Client)(nil)

// Get returns a string value or redis.Nil error when missing.
func (c *Client) Get(ctx context.Context, key string) (string, error) {
	return c.rdb.Get(ctx, key).Result()
}

// Set stores a value with TTL in seconds.
func (c *Client) Set(ctx context.Context, key string, value string, ttlSeconds int) error {
	ttl := time.Duration(ttlSeconds) * time.Second
	return c.rdb.Set(ctx, key, value, ttl).Err()
}

// Delete removes a key.
func (c *Client) Delete(ctx context.Context, key string) error {
	return c.rdb.Del(ctx, key).Err()
}

// Close releases the client.
func (c *Client) Close() error {
	return c.rdb.Close()
}
