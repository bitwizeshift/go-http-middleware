// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package cache

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/bitwizeshift/go-http-middleware/httpserver/cache"
)

// ErrInvalidTTL is the error that [RedisCache.Set] wraps when the lifetime of a
// value is not positive.
var ErrInvalidTTL = errors.New("invalid ttl")

// Commands runs the Redis commands that [RedisCache] uses. Every go-redis
// client satisfies it, including [redis.Client], [redis.ClusterClient],
// [redis.Ring], and [redis.UniversalClient].
type Commands interface {
	// Get returns the value of key, or [redis.Nil] if key does not exist.
	Get(ctx context.Context, key string) *redis.StringCmd

	// Set writes value to key with a lifetime of expiration.
	Set(ctx context.Context, key string, value any, expiration time.Duration) *redis.StatusCmd
}

// RedisCache is a [cache.Cache] that holds values in Redis.
//
// Each process that shares Client reads and writes the same values.
type RedisCache struct {
	// Client runs the commands.
	Client Commands
}

// Get returns the value of key. It returns an error that wraps
// [cache.ErrCacheMiss] if Redis does not hold key, and the error of Client if the
// command fails.
func (rc *RedisCache) Get(ctx context.Context, key string) ([]byte, error) {
	value, err := rc.Client.Get(ctx, key).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, fmt.Errorf("redis get %q: %w", key, cache.ErrCacheMiss)
	}
	if err != nil {
		return nil, err
	}
	return value, nil
}

// Set writes value to key for ttl. It returns an error that wraps
// [ErrInvalidTTL] if ttl is not positive, and the error of Client if the
// command fails.
func (rc *RedisCache) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	if ttl <= 0 {
		return fmt.Errorf("redis set %q: %w: %v", key, ErrInvalidTTL, ttl)
	}
	return rc.Client.Set(ctx, key, value, ttl).Err()
}

var _ cache.Cache = (*RedisCache)(nil)
