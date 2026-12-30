// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package ratetest

import (
	"context"
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/bitwizeshift/go-http-middleware/httpserver/limit/rate"
)

// FixedLimiter returns a [rate.Limiter] that reports decision for every key.
func FixedLimiter(decision rate.Decision) rate.Limiter {
	return limiter{decision: decision}
}

// AllowLimiter returns a [rate.Limiter] that always allows requests.
//
// The resultant [rate.Decision] is deliberately nondeterministic. Do not rely
// on the rate value or the time; the only reliable component of the limit is
// the Allowed field.
func AllowLimiter() rate.Limiter {
	current := rand.Int64() % 1000
	return FixedLimiter(rate.Decision{
		Allowed:   true,
		Limit:     1000,
		Remaining: 1000 - current,
		Reset:     time.Now().Add(30 * time.Second),
	})
}

// DenyLimiter returns a [rate.Limiter] that always denies requests.
//
// The resultant [rate.Decision] is deliberately nondeterministic. Do not rely
// on the rate value or the time; the only reliable component of the limit is
// the Allowed field.
func DenyLimiter() rate.Limiter {
	limit := rand.Int64() % 1000
	return FixedLimiter(rate.Decision{
		Allowed:   false,
		Limit:     limit,
		Remaining: limit,
		Reset:     time.Now().Add(30 * time.Second),
	})
}

type limiter struct {
	decision rate.Decision
}

func (l limiter) Limit(context.Context, string) (rate.Decision, error) {
	return l.decision, nil
}

var _ rate.Limiter = (*limiter)(nil)

// ErrLimiter returns a [rate.Limiter] that decides on no key, and fails with
// err.
func ErrLimiter(err error) rate.Limiter {
	return errLimiter{err: err}
}

type errLimiter struct {
	err error
}

func (el errLimiter) Limit(context.Context, string) (rate.Decision, error) {
	return rate.Decision{}, el.err
}

var _ rate.Limiter = (*errLimiter)(nil)

// MappedLimiter returns a [rate.Limiter] that uses a map to determine the
// decision for each key.
type MappedLimiter map[string]rate.Decision

// Limit returns the [rate.Decision] associated with the given key in the map.
// If the key is not present, it returns an opaque error indicating the key was
// not found.
func (m MappedLimiter) Limit(_ context.Context, key string) (rate.Decision, error) {
	decision, ok := m[key]
	if !ok {
		return rate.Decision{}, fmt.Errorf("key %q not found in MappedLimiter", key)
	}
	return decision, nil
}
