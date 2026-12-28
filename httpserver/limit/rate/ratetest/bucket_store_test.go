package ratetest_test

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

// bubbleStart is the instant at which the clock of a [synctest] bubble starts.
var bubbleStart = time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC)

func TestBucketStore_Load(t *testing.T) {
	t.Parallel()

	testErr := errors.New("test error")
	testCases := []struct {
		name    string
		sut     rate.BucketStore
		want    time.Time
		wantNow time.Time
		wantErr error
	}{
		{
			name:    "Fixed",
			sut:     ratetest.FixedBucketStore(time.Unix(60, 0)),
			want:    time.Unix(60, 0),
			wantNow: bubbleStart,
			wantErr: nil,
		},
		{
			name:    "Contended",
			sut:     ratetest.ContendedBucketStore(time.Unix(60, 0), time.Unix(120, 0)),
			want:    time.Unix(60, 0),
			wantNow: bubbleStart,
			wantErr: nil,
		},
		{
			name:    "Skewed",
			sut:     ratetest.SkewedBucketStore(ratetest.FixedBucketStore(time.Unix(60, 0)), time.Minute),
			want:    time.Unix(60, 0),
			wantNow: bubbleStart.Add(time.Minute),
			wantErr: nil,
		},
		{
			name:    "SkewedErr",
			sut:     ratetest.SkewedBucketStore(ratetest.ErrBucketStore(testErr), time.Minute),
			want:    time.Time{},
			wantNow: time.Time{},
			wantErr: testErr,
		},
		{
			name:    "Delayed",
			sut:     ratetest.DelayedBucketStore(ratetest.FixedBucketStore(time.Unix(60, 0)), time.Second),
			want:    time.Unix(60, 0),
			wantNow: bubbleStart.Add(time.Second),
			wantErr: nil,
		},
		{
			name:    "Err",
			sut:     ratetest.ErrBucketStore(testErr),
			want:    time.Time{},
			wantNow: time.Time{},
			wantErr: testErr,
		},
		{
			name:    "ErrSwap",
			sut:     ratetest.ErrSwapBucketStore(testErr),
			want:    time.Time{},
			wantNow: bubbleStart,
			wantErr: nil,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				// Arrange
				sut := tc.sut
				ctx := context.Background()

				// Act
				full, now, err := sut.Load(ctx, "key")

				// Assert
				if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
					t.Fatalf("BucketStore.Load(...) = %v, want %v", got, want)
				}
				if got, want := full, tc.want; !cmp.Equal(got, want) {
					t.Errorf("BucketStore.Load(...) full = %v, want %v", got, want)
				}
				if got, want := now, tc.wantNow; !cmp.Equal(got, want) {
					t.Errorf("BucketStore.Load(...) now = %v, want %v", got, want)
				}
			})
		})
	}
}

func TestBucketStore_CompareAndSwap(t *testing.T) {
	t.Parallel()

	testErr := errors.New("test error")
	testCases := []struct {
		name    string
		sut     rate.BucketStore
		want    bool
		wantErr error
	}{
		{
			name:    "Fixed",
			sut:     ratetest.FixedBucketStore(time.Unix(60, 0)),
			want:    true,
			wantErr: nil,
		},
		{
			name:    "Contended",
			sut:     ratetest.ContendedBucketStore(time.Unix(60, 0), time.Unix(120, 0)),
			want:    false,
			wantErr: nil,
		},
		{
			name:    "Skewed",
			sut:     ratetest.SkewedBucketStore(ratetest.FixedBucketStore(time.Unix(60, 0)), time.Minute),
			want:    true,
			wantErr: nil,
		},
		{
			name:    "Delayed",
			sut:     ratetest.DelayedBucketStore(ratetest.FixedBucketStore(time.Unix(60, 0)), time.Second),
			want:    true,
			wantErr: nil,
		},
		{
			name:    "Err",
			sut:     ratetest.ErrBucketStore(testErr),
			want:    false,
			wantErr: testErr,
		},
		{
			name:    "ErrSwap",
			sut:     ratetest.ErrSwapBucketStore(testErr),
			want:    false,
			wantErr: testErr,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				// Arrange
				sut := tc.sut
				old := time.Unix(60, 0)
				next := time.Unix(90, 0)
				ctx := context.Background()

				// Act
				swapped, err := sut.CompareAndSwap(ctx, "key", old, next)

				// Assert
				if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
					t.Fatalf("BucketStore.CompareAndSwap(...) = %v, want %v", got, want)
				}
				if got, want := swapped, tc.want; !cmp.Equal(got, want) {
					t.Errorf("BucketStore.CompareAndSwap(...) = %t, want %t", got, want)
				}
			})
		})
	}
}

func TestContendedBucketStore_AfterLastOther_CompletesSwap(t *testing.T) {
	t.Parallel()

	// Arrange
	other := time.Unix(120, 0)
	next := time.Unix(180, 0)
	sut := ratetest.ContendedBucketStore(time.Unix(60, 0), other)
	ctx := context.Background()

	// Act
	lost, lostErr := sut.CompareAndSwap(ctx, "key", time.Unix(60, 0), next)
	full, _, loadErr := sut.Load(ctx, "key")
	swapped, err := sut.CompareAndSwap(ctx, "key", full, next)

	// Assert
	if got, want := errors.Join(lostErr, loadErr, err), error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("ContendedBucketStore(...) = %v, want %v", got, want)
	}
	if got, want := lost, false; !cmp.Equal(got, want) {
		t.Errorf("ContendedBucketStore(...).CompareAndSwap(...) = %t, want %t", got, want)
	}
	if got, want := full, other; !cmp.Equal(got, want) {
		t.Errorf("ContendedBucketStore(...).Load(...) = %v, want %v", got, want)
	}
	if got, want := swapped, true; !cmp.Equal(got, want) {
		t.Errorf("ContendedBucketStore(...).CompareAndSwap(...) = %t, want %t", got, want)
	}
}
