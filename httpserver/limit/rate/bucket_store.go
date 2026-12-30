// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package rate

import (
	"context"
	"time"
)

// BucketStore records the instant at which the token bucket of each key
// becomes full.
//
// A bucket whose instant has passed is full, which is also the state of a key
// that has no instant. A BucketStore may therefore discard an instant that has
// passed.
type BucketStore interface {
	// Load returns the instant that is recorded for key, or the zero time if
	// there is none. It also returns the current time by the clock of the
	// store, which every process that shares the store must observe. It returns
	// an error if the instant or the time could not be read.
	Load(ctx context.Context, key string) (full, now time.Time, err error)

	// CompareAndSwap records next for key if the recorded instant is still old,
	// and reports whether it did. An old that is the zero time matches a key
	// that has no instant. The comparison and the update are one atomic
	// operation. It returns an error if the operation could not be completed.
	CompareAndSwap(ctx context.Context, key string, old, next time.Time) (bool, error)
}
