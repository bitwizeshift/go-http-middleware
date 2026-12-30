// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package cache

import (
	"context"
	"errors"
	"time"
)

// ErrCacheMiss is a sentinel error that [Cache] implementations may return to
// indicate that a value was not found in the cache. This is distinct from a
// traditional error case, and may be handled differently by implementations.
var ErrCacheMiss = errors.New("cache miss")

// Cache holds one value per key for a lifetime.
type Cache interface {
	// Get returns the value of key. It returns an error that wraps [ErrMiss]
	// if the cache does not hold key, or an error if the cache cannot answer.
	Get(ctx context.Context, key string) ([]byte, error)

	// Set writes value to key for ttl. It returns an error if the cache
	// cannot hold the value.
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
}
