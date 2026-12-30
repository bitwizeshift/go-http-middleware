// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package rate

import (
	"context"
	"math"
	"time"
)

// FixedWindow is a [Limiter] that allows Max uses of a key in each window that
// Counter records. The uses of a key reset at the end of each window.
//
// Note: the window approach is imprecise and can lead to unexpected bursts.
// For example, imagine you have a 1-minute window with 100 requests per minute.
// If the first 100 requests all come in at 59 seconds, the next request will be
// at the start of the new window -- which actually allows for 200 requests to
// occur within a 2-second boundary (instead of being ~100 requests per minute).
//
// The better approach for this is to use the [SlidingWindow] instead, which
// uses information from both the previous and current window to give a better
// approximation of API accuracy. Only use this when the naive approach is
// the intended approach.
type FixedWindow struct {
	// Counter records the uses of each key.
	Counter Counter

	// Max is the number of uses a key may make in one window. A Max that is
	// not positive refuses every use.
	Max int64
}

// Limit records one use of key and returns the [Decision] for it. It returns
// the error of Counter if Counter fails.
func (w *FixedWindow) Limit(ctx context.Context, key string) (Decision, error) {
	usage, err := w.Counter.Count(ctx, key)
	if err != nil {
		return Decision{}, err
	}
	return Decision{
		Allowed:   usage.Current <= w.Max,
		Limit:     w.Max,
		Remaining: max(w.Max-usage.Current, 0),
		Reset:     usage.Reset,
		Now:       usage.Now,
		Window:    usage.Reset.Sub(usage.Start),
	}, nil
}

var _ Limiter = (*FixedWindow)(nil)

// SlidingWindow is a [Limiter] that allows Max uses of a key in any span as
// long as one window that Counter records.
//
// It weights the uses of the previous window by the fraction of that window
// which still falls inside the span, and adds the uses of the current window.
//
// The algorithm this follows is detailed by CloudFlare's blog titled: "How we
// built rate limiting capable of scaling to millions of domains" in 2017:
// https://blog.cloudflare.com/counting-things-a-lot-of-different-things/
//
// The general idea of this limiting approach is that it smooths out bursts by
// considering both the previous and current windows, rather than resetting
// the count abruptly at the start of each new window. This prevents situations
// where a burst of max traffic occurs right at the end of the previous window
// and transitioning into the next window -- which often results in temporary
// spikes over the intended window limit.
type SlidingWindow struct {
	// Counter records the uses of each key.
	Counter Counter

	// Max is the number of uses a key may make in one span. A Max that is
	// not positive refuses every use.
	Max int64
}

// Limit records one use of key and returns the [Decision] for it. It returns
// the error of Counter if Counter fails.
func (sw *SlidingWindow) Limit(ctx context.Context, key string) (Decision, error) {
	usage, err := sw.Counter.Count(ctx, key)
	if err != nil {
		return Decision{}, err
	}
	carried := sw.carried(usage, sw.now(usage))
	estimate := usage.Current + carried
	return Decision{
		Allowed:   estimate <= sw.Max,
		Limit:     sw.Max,
		Remaining: max(sw.Max-estimate, 0),
		Reset:     sw.reset(usage, carried),
		Now:       usage.Now,
		Window:    usage.Reset.Sub(usage.Start),
	}, nil
}

// now returns the current time by the clock that usage reports.
func (sw *SlidingWindow) now(usage Usage) time.Time {
	if usage.Now.IsZero() {
		return time.Now()
	}
	return usage.Now
}

// carried returns the uses of the previous window that still count at now,
// which is the previous uses weighted by the fraction of the current window
// that has not yet elapsed.
func (sw *SlidingWindow) carried(usage Usage, now time.Time) int64 {
	period := usage.Reset.Sub(usage.Start)
	if usage.Previous == 0 || period <= 0 {
		return 0
	}
	elapsed := min(max(now.Sub(usage.Start), 0), period)
	weight := 1 - float64(elapsed)/float64(period)
	return int64(math.Ceil(float64(usage.Previous) * weight))
}

// reset returns the earliest instant at which the carried uses fall low
// enough for key to proceed, or the end of the current window if the key may
// proceed now, or if no instant in the current window frees it.
func (sw *SlidingWindow) reset(usage Usage, carried int64) time.Time {
	free := sw.Max - usage.Current
	if free < 0 || free >= carried {
		return usage.Reset
	}
	period := usage.Reset.Sub(usage.Start)
	fraction := 1 - float64(free)/float64(usage.Previous)
	return usage.Start.Add(time.Duration(math.Ceil(fraction * float64(period))))
}

var _ Limiter = (*SlidingWindow)(nil)
