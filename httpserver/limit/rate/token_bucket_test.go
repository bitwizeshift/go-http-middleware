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

// limitAll records each of uses with sut at its instant, and fails the test if
// sut fails.
func limitAll(t *testing.T, sut rate.Limiter, uses []use) {
	t.Helper()
	for _, u := range uses {
		time.Sleep(time.Until(u.at))
		if _, err := sut.Limit(t.Context(), u.key); err != nil {
			t.Fatalf("Limiter.Limit(...) = %v, want nil", err)
		}
	}
}

func TestTokenBucket(t *testing.T) {
	t.Parallel()

	testErr := errors.New("test error")
	testCases := []struct {
		name     string
		store    rate.BucketStore
		capacity int64
		interval time.Duration
		now      time.Time
		want     rate.Decision
		wantErr  error
	}{
		{
			name:     "NewKey",
			store:    ratetest.FixedBucketStore(time.Time{}),
			capacity: 3,
			interval: 10 * time.Second,
			now:      afterStart(0),
			want: rate.Decision{
				Allowed:   true,
				Limit:     3,
				Remaining: 2,
				Reset:     afterStart(10),
				Now:       afterStart(0),
				Window:    30 * time.Second,
			},
			wantErr: nil,
		},
		{
			name:     "LastToken",
			store:    ratetest.FixedBucketStore(afterStart(20)),
			capacity: 3,
			interval: 10 * time.Second,
			now:      afterStart(0),
			want: rate.Decision{
				Allowed:   true,
				Limit:     3,
				Remaining: 0,
				Reset:     afterStart(30),
				Now:       afterStart(0),
				Window:    30 * time.Second,
			},
			wantErr: nil,
		},
		{
			name:     "Empty",
			store:    ratetest.FixedBucketStore(afterStart(30)),
			capacity: 3,
			interval: 10 * time.Second,
			now:      afterStart(0),
			want: rate.Decision{
				Allowed:   false,
				Limit:     3,
				Remaining: 0,
				Reset:     afterStart(10),
				Now:       afterStart(0),
				Window:    30 * time.Second,
			},
			wantErr: nil,
		},
		{
			name:     "BeforeRefill",
			store:    ratetest.FixedBucketStore(afterStart(30)),
			capacity: 3,
			interval: 10 * time.Second,
			now:      afterStart(9),
			want: rate.Decision{
				Allowed:   false,
				Limit:     3,
				Remaining: 0,
				Reset:     afterStart(10),
				Now:       afterStart(9),
				Window:    30 * time.Second,
			},
			wantErr: nil,
		},
		{
			name:     "Refill",
			store:    ratetest.FixedBucketStore(afterStart(30)),
			capacity: 3,
			interval: 10 * time.Second,
			now:      afterStart(10),
			want: rate.Decision{
				Allowed:   true,
				Limit:     3,
				Remaining: 0,
				Reset:     afterStart(40),
				Now:       afterStart(10),
				Window:    30 * time.Second,
			},
			wantErr: nil,
		},
		{
			name:     "PartialRefill",
			store:    ratetest.FixedBucketStore(afterStart(30)),
			capacity: 3,
			interval: 10 * time.Second,
			now:      afterStart(25),
			want: rate.Decision{
				Allowed:   true,
				Limit:     3,
				Remaining: 1,
				Reset:     afterStart(40),
				Now:       afterStart(25),
				Window:    30 * time.Second,
			},
			wantErr: nil,
		},
		{
			name:     "FullRefill",
			store:    ratetest.FixedBucketStore(afterStart(30)),
			capacity: 3,
			interval: 10 * time.Second,
			now:      afterStart(100),
			want: rate.Decision{
				Allowed:   true,
				Limit:     3,
				Remaining: 2,
				Reset:     afterStart(110),
				Now:       afterStart(100),
				Window:    30 * time.Second,
			},
			wantErr: nil,
		},
		{
			name:     "ReducedCapacity",
			store:    ratetest.FixedBucketStore(afterStart(100)),
			capacity: 3,
			interval: 10 * time.Second,
			now:      afterStart(0),
			want: rate.Decision{
				Allowed:   false,
				Limit:     3,
				Remaining: 0,
				Reset:     afterStart(80),
				Now:       afterStart(0),
				Window:    30 * time.Second,
			},
			wantErr: nil,
		},
		{
			name:     "ZeroCapacity",
			store:    ratetest.FixedBucketStore(time.Time{}),
			capacity: 0,
			interval: 10 * time.Second,
			now:      afterStart(0),
			want: rate.Decision{
				Allowed:   false,
				Limit:     0,
				Remaining: 0,
				Reset:     afterStart(10),
				Now:       afterStart(0),
				Window:    0,
			},
			wantErr: nil,
		},
		{
			name:     "ContendedAllowed",
			store:    ratetest.ContendedBucketStore(afterStart(10), afterStart(20)),
			capacity: 3,
			interval: 10 * time.Second,
			now:      afterStart(0),
			want: rate.Decision{
				Allowed:   true,
				Limit:     3,
				Remaining: 0,
				Reset:     afterStart(30),
				Now:       afterStart(0),
				Window:    30 * time.Second,
			},
			wantErr: nil,
		},
		{
			name:     "ContendedRefused",
			store:    ratetest.ContendedBucketStore(afterStart(20), afterStart(30)),
			capacity: 3,
			interval: 10 * time.Second,
			now:      afterStart(0),
			want: rate.Decision{
				Allowed:   false,
				Limit:     3,
				Remaining: 0,
				Reset:     afterStart(10),
				Now:       afterStart(0),
				Window:    30 * time.Second,
			},
			wantErr: nil,
		},
		{
			name:     "ContendedToLimit",
			store:    ratetest.ContendedBucketStore(time.Time{}, time.Time{}),
			capacity: 1,
			interval: 10 * time.Second,
			now:      afterStart(0),
			want: rate.Decision{
				Allowed:   true,
				Limit:     1,
				Remaining: 0,
				Reset:     afterStart(10),
				Now:       afterStart(0),
				Window:    10 * time.Second,
			},
			wantErr: nil,
		},
		{
			name:     "ContendedPastLimit",
			store:    ratetest.ContendedBucketStore(time.Time{}, time.Time{}, time.Time{}),
			capacity: 1,
			interval: 10 * time.Second,
			now:      afterStart(0),
			want:     rate.Decision{},
			wantErr:  rate.ErrContended,
		},
		{
			name:     "StoreClockAhead",
			store:    ratetest.SkewedBucketStore(ratetest.FixedBucketStore(afterStart(120)), 100*time.Second),
			capacity: 3,
			interval: 10 * time.Second,
			now:      afterStart(5),
			want: rate.Decision{
				Allowed:   true,
				Limit:     3,
				Remaining: 0,
				Reset:     afterStart(130),
				Now:       afterStart(105),
				Window:    30 * time.Second,
			},
			wantErr: nil,
		},
		{
			name:     "StoreClockAheadRefused",
			store:    ratetest.SkewedBucketStore(ratetest.FixedBucketStore(afterStart(130)), 100*time.Second),
			capacity: 3,
			interval: 10 * time.Second,
			now:      afterStart(5),
			want: rate.Decision{
				Allowed:   false,
				Limit:     3,
				Remaining: 0,
				Reset:     afterStart(110),
				Now:       afterStart(105),
				Window:    30 * time.Second,
			},
			wantErr: nil,
		},
		{
			name:     "ZeroInterval",
			store:    ratetest.FixedBucketStore(time.Time{}),
			capacity: 3,
			interval: 0,
			now:      afterStart(0),
			want:     rate.Decision{},
			wantErr:  rate.ErrInvalidInterval,
		},
		{
			name:     "NegativeInterval",
			store:    ratetest.FixedBucketStore(time.Time{}),
			capacity: 3,
			interval: -time.Second,
			now:      afterStart(0),
			want:     rate.Decision{},
			wantErr:  rate.ErrInvalidInterval,
		},
		{
			name:     "LoadErr",
			store:    ratetest.ErrBucketStore(testErr),
			capacity: 3,
			interval: 10 * time.Second,
			now:      afterStart(0),
			want:     rate.Decision{},
			wantErr:  testErr,
		},
		{
			name:     "SwapErr",
			store:    ratetest.ErrSwapBucketStore(testErr),
			capacity: 3,
			interval: 10 * time.Second,
			now:      afterStart(0),
			want:     rate.Decision{},
			wantErr:  testErr,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				// Arrange
				sut := &rate.TokenBucket{
					Store:    tc.store,
					Capacity: tc.capacity,
					Interval: tc.interval,
				}
				time.Sleep(time.Until(tc.now))
				ctx := t.Context()

				// Act
				decision, err := sut.Limit(ctx, "key")

				// Assert
				if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
					t.Fatalf("TokenBucket.Limit(...) = %v, want %v", got, want)
				}
				if got, want := decision, tc.want; !cmp.Equal(got, want) {
					t.Errorf("TokenBucket.Limit(...) = diff (-want +got):\n%s", cmp.Diff(want, got))
				}
			})
		})
	}
}

func TestTokenBucket_WithMemoryBucketStore(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		before  []use
		key     string
		now     time.Time
		want    rate.Decision
		wantErr error
	}{
		{
			name:   "SameKey",
			before: []use{useAt("a", 0), useAt("a", 0)},
			key:    "a",
			now:    afterStart(0),
			want: rate.Decision{
				Allowed:   false,
				Limit:     2,
				Remaining: 0,
				Reset:     afterStart(10),
				Now:       afterStart(0),
				Window:    20 * time.Second,
			},
			wantErr: nil,
		},
		{
			name:   "OtherKey",
			before: []use{useAt("b", 0), useAt("b", 0)},
			key:    "a",
			now:    afterStart(0),
			want: rate.Decision{
				Allowed:   true,
				Limit:     2,
				Remaining: 1,
				Reset:     afterStart(10),
				Now:       afterStart(0),
				Window:    20 * time.Second,
			},
			wantErr: nil,
		},
		{
			name:   "RefusedTakesNothing",
			before: []use{useAt("a", 0), useAt("a", 0), useAt("a", 0), useAt("a", 0), useAt("a", 0)},
			key:    "a",
			now:    afterStart(10),
			want: rate.Decision{
				Allowed:   true,
				Limit:     2,
				Remaining: 0,
				Reset:     afterStart(30),
				Now:       afterStart(10),
				Window:    20 * time.Second,
			},
			wantErr: nil,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				// Arrange
				sut := &rate.TokenBucket{
					Store:    &rate.MemoryBucketStore{},
					Capacity: 2,
					Interval: 10 * time.Second,
				}
				limitAll(t, sut, tc.before)
				time.Sleep(time.Until(tc.now))
				ctx := t.Context()

				// Act
				decision, err := sut.Limit(ctx, tc.key)

				// Assert
				if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
					t.Fatalf("TokenBucket.Limit(...) = %v, want %v", got, want)
				}
				if got, want := decision, tc.want; !cmp.Equal(got, want) {
					t.Errorf("TokenBucket.Limit(...) = diff (-want +got):\n%s", cmp.Diff(want, got))
				}
			})
		})
	}
}

func TestTokenBucket_WithCanceledContext_StopsAfterLostSwap(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		// Arrange
		sut := &rate.TokenBucket{
			Store:    ratetest.ContendedBucketStore(afterStart(10), afterStart(20)),
			Capacity: 3,
			Interval: 10 * time.Second,
		}
		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		// Act
		decision, err := sut.Limit(ctx, "key")

		// Assert
		if got, want := err, context.Canceled; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
			t.Fatalf("TokenBucket.Limit(...) = %v, want %v", got, want)
		}
		if got, want := decision, (rate.Decision{}); !cmp.Equal(got, want) {
			t.Errorf("TokenBucket.Limit(...) = diff (-want +got):\n%s", cmp.Diff(want, got))
		}
	})
}
