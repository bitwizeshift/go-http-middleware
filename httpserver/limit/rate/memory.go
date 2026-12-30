// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package rate

import (
	"context"
	"sync"
	"time"
)

// MemoryCounter is a [Counter] that records uses in process memory.
//
// Windows align to the Unix epoch, so window k spans the half-open interval
// from k*Period to (k+1)*Period. A [Counter] over a shared store that uses
// the same alignment records into the same windows as a MemoryCounter.
//
// The count is local to one process. It removes each window that ended
// before the previous window as it records new uses. A MemoryCounter must
// not be copied after its first use.
type MemoryCounter struct {
	// Period is the length of one window. It must be positive.
	Period time.Duration

	mu      sync.Mutex
	windows map[string]*window

	// swept is the number of windows that remained after the last sweep.
	swept int
}

// window is the recorded uses of one key.
type window struct {
	// index is the window number since the Unix epoch.
	index int64

	// current is the number of uses in window index.
	current int64

	// previous is the number of uses in window index-1.
	previous int64
}

// Count records one use of key in the window that holds the current time. It
// returns the [Usage] of key after that use, and never fails.
func (mc *MemoryCounter) Count(_ context.Context, key string) (Usage, error) {
	index := mc.index(time.Now())

	mc.mu.Lock()
	defer mc.mu.Unlock()

	w := mc.window(key)
	w.advance(index)
	mc.sweep(index)

	return mc.usage(w), nil
}

// index returns the number of the window that holds t.
func (mc *MemoryCounter) index(t time.Time) int64 {
	return t.UnixNano() / int64(mc.Period)
}

// window returns the recorded uses of key, and records none if key is new.
func (mc *MemoryCounter) window(key string) *window {
	if mc.windows == nil {
		mc.windows = make(map[string]*window)
	}
	w, ok := mc.windows[key]
	if !ok {
		w = &window{index: -1}
		mc.windows[key] = w
	}
	return w
}

// usage reports w as a [Usage].
func (mc *MemoryCounter) usage(w *window) Usage {
	start := time.Unix(0, w.index*int64(mc.Period))
	return Usage{
		Current:  w.current,
		Previous: w.previous,
		Start:    start,
		Reset:    start.Add(mc.Period),
	}
}

// sweep removes each window that is stale at index once the windows have
// doubled since the last sweep, so that the cost of a sweep is amortized
// across the uses that grew the map.
func (mc *MemoryCounter) sweep(index int64) {
	if len(mc.windows) <= 2*mc.swept {
		return
	}
	for key, w := range mc.windows {
		if w.stale(index) {
			delete(mc.windows, key)
		}
	}
	mc.swept = len(mc.windows)
}

// advance records one use in window index, and carries the uses of window
// index-1 into previous.
func (w *window) advance(index int64) {
	switch w.index {
	case index:
		w.current++
		return
	case index - 1:
		w.previous = w.current
	default:
		w.previous = 0
	}
	w.index = index
	w.current = 1
}

// stale reports whether w holds no use that counts at window index.
func (w *window) stale(index int64) bool {
	return w.index < index-1
}

var _ Counter = (*MemoryCounter)(nil)
