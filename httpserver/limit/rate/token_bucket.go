// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package rate

import (
	"context"
	"errors"
	"fmt"
	"time"
)

var (
	// ErrInvalidInterval is the error that [TokenBucket.Limit] wraps when the
	// Interval of the bucket is not positive.
	ErrInvalidInterval = errors.New("invalid interval")

	// ErrContended is the error that [TokenBucket.Limit] wraps when other uses
	// of a key change its bucket more times than the bucket has tokens.
	ErrContended = errors.New("bucket contended")
)

// TokenBucket is a [Limiter] that allows a use of a key while the bucket of
// that key holds a token.
//
// The bucket of a key starts full. Each allowed use takes one token, and the
// bucket gains one token each Interval until it holds Capacity tokens. This
// permits a burst of Capacity uses, and a sustained rate of one use each
// Interval.
//
// A key that spends a full burst also spends the tokens that the bucket gains
// afterward, so a span of [Decision.Window] can hold up to twice
// [Decision.Limit] uses.
//
// The clock of Store measures the refill, so processes whose clocks differ can
// share a bucket.
type TokenBucket struct {
	// Store records the state of the bucket of each key.
	Store BucketStore

	// Capacity is the number of tokens in a full bucket. A Capacity that is not
	// positive refuses every use.
	Capacity int64

	// Interval is the time in which a bucket gains one token. It must be
	// positive.
	Interval time.Duration
}

// Limit takes one token from the bucket of key if the bucket holds one, and
// returns the [Decision] for it. A refused use leaves the bucket unchanged.
//
// It returns the error of Store if Store fails, and the error of ctx if ctx
// ends while other uses of key change the bucket. It returns an error that
// wraps [ErrInvalidInterval] if Interval is not positive, and one that wraps
// [ErrContended] if other uses of key change the bucket more than Capacity
// times.
func (tb *TokenBucket) Limit(ctx context.Context, key string) (Decision, error) {
	if tb.Interval <= 0 {
		return Decision{}, fmt.Errorf("token bucket: %w: %v", ErrInvalidInterval, tb.Interval)
	}
	// Each lost swap is a token that another use took, so a bucket is empty
	// after Capacity lost swaps, and the next attempt refuses the use.
	for lost := int64(0); lost <= max(tb.Capacity, 0); lost++ {
		decision, decided, err := tb.try(ctx, key)
		if err != nil {
			return Decision{}, err
		}
		if decided {
			return decision, nil
		}
		if err := ctx.Err(); err != nil {
			return Decision{}, err
		}
	}
	return Decision{}, fmt.Errorf("token bucket: %w", ErrContended)
}

// try makes one attempt to decide on a use of key. It reports false if another
// use of key changed the bucket during the attempt.
func (tb *TokenBucket) try(ctx context.Context, key string) (Decision, bool, error) {
	full, now, err := tb.Store.Load(ctx, key)
	if err != nil {
		return Decision{}, false, err
	}
	next := tb.take(full, now)
	if next.Sub(now) > tb.window() {
		return tb.refused(next, now), true, nil
	}
	swapped, err := tb.Store.CompareAndSwap(ctx, key, full, next)
	if err != nil {
		return Decision{}, false, err
	}
	return tb.allowed(next, now), swapped, nil
}

// take returns the instant at which a bucket that becomes full at full would
// become full if a use at now took one token from it.
func (tb *TokenBucket) take(full, now time.Time) time.Time {
	if full.Before(now) {
		full = now
	}
	return full.Add(tb.Interval)
}

// window returns the time in which an empty bucket becomes full.
func (tb *TokenBucket) window() time.Duration {
	return time.Duration(tb.Capacity) * tb.Interval
}

// allowed returns the [Decision] for a use at now that leaves a bucket which
// becomes full at next.
func (tb *TokenBucket) allowed(next, now time.Time) Decision {
	return Decision{
		Allowed:   true,
		Limit:     tb.Capacity,
		Remaining: int64((tb.window() - next.Sub(now)) / tb.Interval),
		Reset:     next,
		Now:       now,
		Window:    tb.window(),
	}
}

// refused returns the [Decision] for a use at now that would have left a bucket
// which becomes full at next. The bucket holds the token for that use one
// window before next.
func (tb *TokenBucket) refused(next, now time.Time) Decision {
	return Decision{
		Allowed:   false,
		Limit:     tb.Capacity,
		Remaining: 0,
		Reset:     next.Add(-tb.window()),
		Now:       now,
		Window:    tb.window(),
	}
}

var _ Limiter = (*TokenBucket)(nil)
