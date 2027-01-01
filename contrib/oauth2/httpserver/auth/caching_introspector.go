// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package auth

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"errors"
	"time"

	"github.com/bitwizeshift/go-http-middleware/httpserver/cache"
)

// CacheErrorPolicy receives each cache error that [CachingIntrospector]
// encounters. The introspection continues after each error.
type CacheErrorPolicy interface {
	// OnGetError receives the error of Cache.Get, or the error of a stored entry
	// that does not decode.
	OnGetError(ctx context.Context, err error)

	// OnSetError receives the error of Cache.Set, or the error of token
	// information that does not encode.
	OnSetError(ctx context.Context, err error)
}

// noOpCacheErrorPolicy is the [CacheErrorPolicy] that does nothing.
type noOpCacheErrorPolicy struct{}

func (noOpCacheErrorPolicy) OnGetError(context.Context, error) {}

func (noOpCacheErrorPolicy) OnSetError(context.Context, error) {}

var _ CacheErrorPolicy = (*noOpCacheErrorPolicy)(nil)

// CachingIntrospector is an [Introspector] that stores the [TokenInfo] of each
// active token in a [cache.Cache].
//
// A token that is revoked will stay active in the cache until its entry
// expires. TTL is the longest time that a revoked token stays accepted.
type CachingIntrospector struct {
	// Introspector retrieves the information of a token that Cache does not
	// hold. It is required.
	Introspector Introspector

	// Cache holds the stored token information. It is required.
	Cache cache.Cache

	// TTL is the maximum lifetime of an entry. It must be positive. An entry
	// expires earlier if its token expires earlier.
	TTL time.Duration

	// Prefix is a unique prefix used to make keys uniquely identifiable in the
	// cache against other possible introspectors. Introspectors that share a
	// cache but query different authorization servers must have different
	// prefixes.
	Prefix string

	// ErrorPolicy receives each cache error. It does nothing if nil.
	ErrorPolicy CacheErrorPolicy
}

// Introspect returns the [TokenInfo] that the cache holds for token. If the
// cache does not hold it, Introspect returns the result of the wrapped
// [Introspector], or its error.
func (i *CachingIntrospector) Introspect(ctx context.Context, token string) (TokenInfo, error) {
	key := i.key(token)
	if info, ok := i.load(ctx, key); ok {
		return info, nil
	}

	info, err := i.Introspector.Introspect(ctx, token)
	if err != nil {
		return TokenInfo{}, err
	}

	if ttl := i.lifetime(info); info.Active && ttl > 0 {
		i.store(ctx, key, info, ttl)
	}
	return info, nil
}

var _ Introspector = (*CachingIntrospector)(nil)

// key returns the cache key of token. The hash keeps the token itself out of
// the cache.
func (i *CachingIntrospector) key(token string) string {
	sum := sha256.Sum256([]byte(token))
	return i.Prefix + hex.EncodeToString(sum[:])
}

// lifetime returns the time for which an entry of info is valid.
func (i *CachingIntrospector) lifetime(info TokenInfo) time.Duration {
	if info.Expires == 0 {
		return i.TTL
	}
	return min(i.TTL, time.Until(time.Unix(info.Expires, 0)))
}

// load returns the entry of key, and reports whether the cache holds one.
func (i *CachingIntrospector) load(ctx context.Context, key string) (TokenInfo, bool) {
	data, err := i.Cache.Get(ctx, key)
	if errors.Is(err, cache.ErrCacheMiss) {
		return TokenInfo{}, false
	}
	if err != nil {
		i.policy().OnGetError(ctx, err)
		return TokenInfo{}, false
	}

	var info TokenInfo
	if err := json.Unmarshal(data, &info); err != nil {
		i.policy().OnGetError(ctx, err)
		return TokenInfo{}, false
	}
	return info, true
}

// store writes info to the cache under key for ttl.
func (i *CachingIntrospector) store(ctx context.Context, key string, info TokenInfo, ttl time.Duration) {
	data, err := json.Marshal(info)
	if err != nil {
		i.policy().OnSetError(ctx, err)
		return
	}
	if err := i.Cache.Set(ctx, key, data, ttl); err != nil {
		i.policy().OnSetError(ctx, err)
	}
}

func (i *CachingIntrospector) policy() CacheErrorPolicy {
	return cmp.Or(i.ErrorPolicy, CacheErrorPolicy(noOpCacheErrorPolicy{}))
}
