// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package rate

import (
	"context"
	"time"
)

// Decision is the outcome of a [Limiter] for one request.
type Decision struct {
	// Allowed reports whether the request may proceed.
	Allowed bool

	// Limit is the number of uses the policy permits per window.
	Limit int64

	// Remaining is the number of uses left before the policy refuses, or zero
	// if none are left.
	Remaining int64

	// Reset is the earliest instant at which a refused key may proceed, or at
	// which Remaining returns to Limit for an allowed key.
	Reset time.Time

	// Now is the current time by the clock that Reset uses. It is zero if that
	// is the clock of this process.
	Now time.Time

	// Window is the length of the span that Limit applies to.
	Window time.Duration
}

// Limiter decides whether a request that counts against a key may proceed.
type Limiter interface {
	// Limit records one use of key and returns the [Decision] for it. It
	// returns an error if no decision could be made.
	Limit(ctx context.Context, key string) (Decision, error)
}

// LimiterFunc is a function type that implements [Limiter].
type LimiterFunc func(ctx context.Context, key string) (Decision, error)

// Limit calls f.
func (f LimiterFunc) Limit(ctx context.Context, key string) (Decision, error) {
	return f(ctx, key)
}

var _ Limiter = (*LimiterFunc)(nil)
