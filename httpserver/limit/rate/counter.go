// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package rate

import (
	"context"
	"time"
)

// Usage reports the uses of one key that a [Counter] recorded.
type Usage struct {
	// Current is the number of uses in the window that holds the current time,
	// including the use that produced this Usage.
	Current int64

	// Previous is the number of uses in the window before the current one.
	Previous int64

	// Start is the instant the current window began.
	Start time.Time

	// Reset is the instant the current window ends.
	Reset time.Time

	// Now is the current time by the clock that Start and Reset use. It is zero
	// if that is the clock of this process.
	Now time.Time
}

// Counter records uses of a key in consecutive windows of one fixed period.
//
// The current time alone selects the window, so every process that shares a
// Counter records a use into the same window. A Counter that many processes
// share must select the window by one clock, and report the time of that clock
// in [Usage.Now].
type Counter interface {
	// Count records one use of key in the window that holds the current time,
	// and returns the [Usage] of key after that use. It returns an error if
	// the use could not be recorded.
	Count(ctx context.Context, key string) (Usage, error)
}

// CounterFunc is a function type that implements [Counter].
type CounterFunc func(ctx context.Context, key string) (Usage, error)

// Count calls f.
func (f CounterFunc) Count(ctx context.Context, key string) (Usage, error) {
	return f(ctx, key)
}

var _ Counter = (*CounterFunc)(nil)
