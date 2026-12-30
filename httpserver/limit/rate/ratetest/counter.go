// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package ratetest

import (
	"context"
	"fmt"

	"github.com/bitwizeshift/go-http-middleware/httpserver/limit/rate"
)

// FixedCounter returns a [rate.FixedCounter] that reports usage for every key.
func FixedCounter(usage rate.Usage) rate.Counter {
	return counter{usage: usage}
}

type counter struct {
	usage rate.Usage
}

func (c counter) Count(context.Context, string) (rate.Usage, error) {
	return c.usage, nil
}

var _ rate.Counter = (*counter)(nil)

// MappedCounter is a [rate.Counter] that reports usage based on a map of keys
// to usage.
type MappedCounter map[string]rate.Usage

// Count returns the usage for the given key, or an opaque error indicating the
// key was not found if it's unavailable.
func (mc MappedCounter) Count(_ context.Context, key string) (rate.Usage, error) {
	usage, ok := mc[key]
	if !ok {
		return rate.Usage{}, fmt.Errorf("key %q not found in MappedCounter", key)
	}
	return usage, nil
}

var _ rate.Counter = (MappedCounter)(nil)

// ErrCounter returns a [rate.Counter] that records no use, and fails with
// err.
func ErrCounter(err error) rate.Counter {
	return errCounter{err: err}
}

type errCounter struct {
	err error
}

func (ec errCounter) Count(context.Context, string) (rate.Usage, error) {
	return rate.Usage{}, ec.err
}

var _ rate.Counter = (*errCounter)(nil)
