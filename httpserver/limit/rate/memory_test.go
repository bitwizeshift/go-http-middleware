package rate_test

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/bitwizeshift/go-http-middleware/httpserver/limit/rate"
)

// period is the window length of every counter in this file.
const period = time.Minute

// bubbleStart is the instant at which the clock of a [synctest] bubble starts.
// It is also the start of a window, because it is a multiple of period since
// the Unix epoch.
var bubbleStart = time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC)

// afterStart returns the instant sec seconds after bubbleStart.
func afterStart(sec int64) time.Time {
	return bubbleStart.Add(time.Duration(sec) * time.Second)
}

// use is one recorded use of key at instant at.
type use struct {
	key string
	at  time.Time
}

// useAt returns a use of key at sec seconds after bubbleStart.
func useAt(key string, sec int64) use {
	return use{key: key, at: afterStart(sec)}
}

// usageAt returns the [rate.Usage] of a window that starts sec seconds after
// bubbleStart and lasts one period.
func usageAt(sec, current, previous int64) rate.Usage {
	start := afterStart(sec)
	return rate.Usage{
		Current:  current,
		Previous: previous,
		Start:    start,
		Reset:    start.Add(period),
	}
}

// count records one use of key with sut, and fails the test if sut fails.
func count(t *testing.T, sut rate.Counter, key string) {
	t.Helper()
	if _, err := sut.Count(context.Background(), key); err != nil {
		t.Fatalf("MemoryCounter.Count(...) = %v, want nil", err)
	}
}

func TestMemoryCounter(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		before []use
		key    string
		now    time.Time
		want   rate.Usage
	}{
		{
			name:   "FirstUse",
			before: nil,
			key:    "a",
			now:    afterStart(125),
			want:   usageAt(120, 1, 0),
		},
		{
			name:   "RepeatUse",
			before: []use{useAt("a", 121), useAt("a", 122)},
			key:    "a",
			now:    afterStart(125),
			want:   usageAt(120, 3, 0),
		},
		{
			name:   "NextWindow",
			before: []use{useAt("a", 100), useAt("a", 110)},
			key:    "a",
			now:    afterStart(125),
			want:   usageAt(120, 1, 2),
		},
		{
			name:   "SkippedWindow",
			before: []use{useAt("a", 50)},
			key:    "a",
			now:    afterStart(125),
			want:   usageAt(120, 1, 0),
		},
		{
			name:   "SeparateKeys",
			before: []use{useAt("b", 121), useAt("b", 122)},
			key:    "a",
			now:    afterStart(125),
			want:   usageAt(120, 1, 0),
		},
		{
			name:   "WindowBoundary",
			before: []use{useAt("a", 179)},
			key:    "a",
			now:    afterStart(180),
			want:   usageAt(180, 1, 1),
		},
		{
			name:   "SweptStale",
			before: []use{useAt("a", 0), useAt("b", 190), useAt("c", 190)},
			key:    "a",
			now:    afterStart(190),
			want:   usageAt(180, 1, 0),
		},
		{
			name:   "SweptRetainsPrevious",
			before: []use{useAt("a", 100), useAt("b", 130), useAt("c", 130)},
			key:    "a",
			now:    afterStart(130),
			want:   usageAt(120, 1, 1),
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				// Arrange
				sut := &rate.MemoryCounter{
					Period: period,
				}
				for _, u := range tc.before {
					time.Sleep(time.Until(u.at))
					count(t, sut, u.key)
				}
				time.Sleep(time.Until(tc.now))
				ctx := context.Background()

				// Act
				usage, err := sut.Count(ctx, tc.key)

				// Assert
				if got, want := err, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
					t.Fatalf("MemoryCounter.Count(...) = %v, want %v", got, want)
				}
				if got, want := usage, tc.want; !cmp.Equal(got, want) {
					t.Errorf("MemoryCounter.Count(...) = diff (-want +got):\n%s", cmp.Diff(want, got))
				}
			})
		})
	}
}
