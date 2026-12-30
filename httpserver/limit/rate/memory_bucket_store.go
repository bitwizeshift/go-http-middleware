// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package rate

import (
	"context"
	"sync"
	"time"
)

// MemoryBucketStore is a [BucketStore] that records instants in process
// memory.
//
// The instants are local to one process. It removes the instants that have
// passed as it records new ones. A MemoryBucketStore must not be copied after
// its first use.
type MemoryBucketStore struct {
	mu   sync.Mutex
	full map[string]time.Time

	// swept is the number of instants that remained after the last sweep.
	swept int
}

// Load returns the instant that is recorded for key, or the zero time if there
// is none. It also returns the current time, and never fails.
func (mbs *MemoryBucketStore) Load(_ context.Context, key string) (full, now time.Time, err error) {
	mbs.mu.Lock()
	defer mbs.mu.Unlock()

	return mbs.full[key], time.Now(), nil
}

// CompareAndSwap records next for key if the recorded instant is still old,
// and reports whether it did. It never fails.
func (mbs *MemoryBucketStore) CompareAndSwap(_ context.Context, key string, old, next time.Time) (bool, error) {
	now := time.Now()

	mbs.mu.Lock()
	defer mbs.mu.Unlock()

	if !mbs.full[key].Equal(old) {
		return false, nil
	}
	if mbs.full == nil {
		mbs.full = make(map[string]time.Time)
	}
	mbs.full[key] = next
	mbs.sweep(now)

	return true, nil
}

// sweep removes each instant that is not after now once the instants have
// doubled since the last sweep, so that the cost of a sweep is amortized
// across the uses that grew the map.
func (mbs *MemoryBucketStore) sweep(now time.Time) {
	if len(mbs.full) <= 2*mbs.swept {
		return
	}
	for key, full := range mbs.full {
		if !full.After(now) {
			delete(mbs.full, key)
		}
	}
	mbs.swept = len(mbs.full)
}

var _ BucketStore = (*MemoryBucketStore)(nil)
