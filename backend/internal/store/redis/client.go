// Package redis wraps go-redis for IncidentIQ caching and live timeline use cases.
package redis

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

type Client struct {
	rdb *redis.Client
}

// New parses the redis URL, dials, and verifies connectivity with PING.
func New(ctx context.Context, url string) (*Client, error) {
	opts, err := redis.ParseURL(url)
	if err != nil {
		return nil, fmt.Errorf("parse REDIS_URL: %w", err)
	}
	rdb := redis.NewClient(opts)
	if err := rdb.Ping(ctx).Err(); err != nil {
		_ = rdb.Close()
		return nil, fmt.Errorf("ping redis: %w", err)
	}
	return &Client{rdb: rdb}, nil
}

func (c *Client) Close() error {
	return c.rdb.Close()
}

// Raw exposes the underlying client for components that need it (e.g. the
// rate-limiter Lua script). Callers should prefer the typed helpers in this
// package whenever possible.
func (c *Client) Raw() *redis.Client {
	return c.rdb
}
