// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package cachetest

import (
	"context"
	"fmt"
	"time"

	"github.com/bitwizeshift/go-http-middleware/httpserver/cache"
)

// ErrCache returns a [cache.Cache] that holds nothing, and fails every Get
// and Set with err.
func ErrCache(err error) cache.Cache {
	return errCache{err: err}
}

type errCache struct {
	err error
}

func (ec errCache) Get(context.Context, string) ([]byte, error) {
	return nil, ec.err
}

func (ec errCache) Set(context.Context, string, []byte, time.Duration) error {
	return ec.err
}

var _ cache.Cache = (*errCache)(nil)

// SetErrCache returns a [cache.Cache] that holds nothing. Every Get misses
// with an error that wraps [cache.ErrCacheMiss], and every Set fails with err.
func SetErrCache(err error) cache.Cache {
	return setErrCache{err: err}
}

type setErrCache struct {
	err error
}

func (sec setErrCache) Get(_ context.Context, key string) ([]byte, error) {
	return nil, fmt.Errorf("get %q: %w", key, cache.ErrCacheMiss)
}

func (sec setErrCache) Set(context.Context, string, []byte, time.Duration) error {
	return sec.err
}

var _ cache.Cache = (*setErrCache)(nil)
