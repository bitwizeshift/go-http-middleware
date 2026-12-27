package rate_test

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/bitwizeshift/go-http-middleware/httpserver/limit/rate"
	"github.com/bitwizeshift/go-http-middleware/httpserver/limit/rate/ratetest"
)

// windowStart and windowReset bound the window that every usage fixture in
// this file reports.
var (
	windowStart = afterStart(120)
	windowReset = windowStart.Add(period)
)

// counterWith returns a [rate.Counter] that reports current and previous uses
// inside the fixture window.
func counterWith(current, previous int64) rate.Counter {
	return ratetest.FixedCounter(rate.Usage{
		Current:  current,
		Previous: previous,
		Start:    windowStart,
		Reset:    windowReset,
	})
}

// decisionOf returns a [rate.Decision] with a limit of ten over the fixture
// window.
func decisionOf(allowed bool, remaining int64, reset time.Time) rate.Decision {
	return rate.Decision{
		Allowed:   allowed,
		Limit:     10,
		Remaining: remaining,
		Reset:     reset,
		Window:    period,
	}
}

func TestFixedWindow(t *testing.T) {
	t.Parallel()

	testErr := errors.New("test error")
	testCases := []struct {
		name    string
		counter rate.Counter
		max     int64
		want    rate.Decision
		wantErr error
	}{
		{
			name:    "BelowMax",
			counter: counterWith(3, 0),
			max:     10,
			want:    decisionOf(true, 7, windowReset),
			wantErr: nil,
		},
		{
			name:    "AtMax",
			counter: counterWith(10, 0),
			max:     10,
			want:    decisionOf(true, 0, windowReset),
			wantErr: nil,
		},
		{
			name:    "AboveMax",
			counter: counterWith(11, 0),
			max:     10,
			want:    decisionOf(false, 0, windowReset),
			wantErr: nil,
		},
		{
			name:    "PreviousIgnored",
			counter: counterWith(1, 100),
			max:     10,
			want:    decisionOf(true, 9, windowReset),
			wantErr: nil,
		},
		{
			name:    "ZeroMax",
			counter: counterWith(1, 0),
			max:     0,
			want:    rate.Decision{Reset: windowReset, Window: period},
			wantErr: nil,
		},
		{
			name: "CounterClock",
			counter: ratetest.FixedCounter(rate.Usage{
				Current:  3,
				Previous: 0,
				Start:    windowStart,
				Reset:    windowReset,
				Now:      windowStart.Add(30 * time.Second),
			}),
			max: 10,
			want: rate.Decision{
				Allowed:   true,
				Limit:     10,
				Remaining: 7,
				Reset:     windowReset,
				Now:       windowStart.Add(30 * time.Second),
				Window:    period,
			},
			wantErr: nil,
		},
		{
			name:    "CounterErr",
			counter: ratetest.ErrCounter(testErr),
			max:     10,
			want:    rate.Decision{},
			wantErr: testErr,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := &rate.FixedWindow{
				Counter: tc.counter,
				Max:     tc.max,
			}
			ctx := context.Background()

			// Act
			decision, err := sut.Limit(ctx, "key")

			// Assert
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("FixedWindow.Limit(...) = %v, want %v", got, want)
			}
			if got, want := decision, tc.want; !cmp.Equal(got, want) {
				t.Errorf("FixedWindow.Limit(...) = diff (-want +got):\n%s", cmp.Diff(want, got))
			}
		})
	}
}

func TestSlidingWindow(t *testing.T) {
	t.Parallel()

	testErr := errors.New("test error")
	testCases := []struct {
		name    string
		counter rate.Counter
		max     int64
		now     time.Time
		want    rate.Decision
		wantErr error
	}{
		{
			name:    "StartOfWindow",
			counter: counterWith(1, 10),
			max:     10,
			now:     windowStart,
			want:    decisionOf(false, 0, windowStart.Add(6*time.Second)),
			wantErr: nil,
		},
		{
			name:    "MidWindow",
			counter: counterWith(4, 10),
			max:     10,
			now:     windowStart.Add(30 * time.Second),
			want:    decisionOf(true, 1, windowReset),
			wantErr: nil,
		},
		{
			name:    "EndOfWindow",
			counter: counterWith(10, 10),
			max:     10,
			now:     windowReset,
			want:    decisionOf(true, 0, windowReset),
			wantErr: nil,
		},
		{
			name:    "WeightedReset",
			counter: counterWith(6, 8),
			max:     10,
			now:     windowStart.Add(10 * time.Second),
			want:    decisionOf(false, 0, windowStart.Add(30*time.Second)),
			wantErr: nil,
		},
		{
			name:    "CurrentAboveMax",
			counter: counterWith(11, 10),
			max:     10,
			now:     windowStart.Add(30 * time.Second),
			want:    decisionOf(false, 0, windowReset),
			wantErr: nil,
		},
		{
			name:    "NoPrevious",
			counter: counterWith(3, 0),
			max:     10,
			now:     windowStart,
			want:    decisionOf(true, 7, windowReset),
			wantErr: nil,
		},
		{
			name:    "ZeroMax",
			counter: counterWith(1, 0),
			max:     0,
			now:     windowStart,
			want:    rate.Decision{Reset: windowReset, Window: period},
			wantErr: nil,
		},
		{
			name: "CounterClock",
			counter: ratetest.FixedCounter(rate.Usage{
				Current:  4,
				Previous: 10,
				Start:    windowStart,
				Reset:    windowReset,
				Now:      windowStart.Add(30 * time.Second),
			}),
			max: 10,
			now: windowStart,
			want: rate.Decision{
				Allowed:   true,
				Limit:     10,
				Remaining: 1,
				Reset:     windowReset,
				Now:       windowStart.Add(30 * time.Second),
				Window:    period,
			},
			wantErr: nil,
		},
		{
			name:    "CounterErr",
			counter: ratetest.ErrCounter(testErr),
			max:     10,
			now:     windowStart,
			want:    rate.Decision{},
			wantErr: testErr,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				// Arrange
				sut := &rate.SlidingWindow{
					Counter: tc.counter,
					Max:     tc.max,
				}
				time.Sleep(time.Until(tc.now))
				ctx := context.Background()

				// Act
				decision, err := sut.Limit(ctx, "key")

				// Assert
				if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
					t.Fatalf("SlidingWindow.Limit(...) = %v, want %v", got, want)
				}
				if got, want := decision, tc.want; !cmp.Equal(got, want) {
					t.Errorf("SlidingWindow.Limit(...) = diff (-want +got):\n%s", cmp.Diff(want, got))
				}
			})
		})
	}
}
