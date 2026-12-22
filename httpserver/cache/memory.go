package cache

import (
	"bytes"
	"context"
	"fmt"
	"sync"
	"time"
)

// MemoryCache is a [Cache] that holds values in process memory.
//
// The values are local to one process. A MemoryCache must not be copied
// after its first use.
type MemoryCache struct {
	// Clock returns the current time. It is [time.Now] if nil.
	Clock func() time.Time

	mu      sync.Mutex
	entries map[string]memoryEntry

	// swept is the number of entries that remained after the last sweep.
	swept int
}

// memoryEntry is one stored value and the instant it expires.
type memoryEntry struct {
	value   []byte
	expires time.Time
}

// Get returns a copy of the value of key. It returns an error that wraps
// [ErrCacheMiss] if the cache does not hold key, or if the value of key expired.
func (mc *MemoryCache) Get(_ context.Context, key string) ([]byte, error) {
	now := mc.now()

	mc.mu.Lock()
	defer mc.mu.Unlock()

	e, ok := mc.entries[key]
	if !ok {
		return nil, fmt.Errorf("memory get %q: %w", key, ErrCacheMiss)
	}
	if e.expired(now) {
		delete(mc.entries, key)
		return nil, fmt.Errorf("memory get %q: %w", key, ErrCacheMiss)
	}
	return bytes.Clone(e.value), nil
}

// Set writes a copy of value to key for ttl, and never fails.
func (mc *MemoryCache) Set(_ context.Context, key string, value []byte, ttl time.Duration) error {
	now := mc.now()

	mc.mu.Lock()
	defer mc.mu.Unlock()

	if mc.entries == nil {
		mc.entries = make(map[string]memoryEntry)
	}
	mc.entries[key] = memoryEntry{
		value:   bytes.Clone(value),
		expires: now.Add(ttl),
	}
	mc.sweep(now)

	return nil
}

func (mc *MemoryCache) now() time.Time {
	if mc.Clock == nil {
		return time.Now()
	}
	return mc.Clock()
}

// sweep removes each entry that expired at now once the entries have doubled
// since the last sweep, so that the cost of a sweep is amortized across the
// writes that grew the map.
func (mc *MemoryCache) sweep(now time.Time) {
	if len(mc.entries) <= 2*mc.swept {
		return
	}
	for key, e := range mc.entries {
		if e.expired(now) {
			delete(mc.entries, key)
		}
	}
	mc.swept = len(mc.entries)
}

// expired reports whether e holds no value at now.
func (e memoryEntry) expired(now time.Time) bool {
	return !e.expires.After(now)
}

var _ Cache = (*MemoryCache)(nil)
