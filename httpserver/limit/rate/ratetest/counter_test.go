package ratetest_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/bitwizeshift/go-http-middleware/httpserver/limit/rate"
	"github.com/bitwizeshift/go-http-middleware/httpserver/limit/rate/ratetest"
)

func TestFixedCounter_Count_ReturnsUsage(t *testing.T) {
	t.Parallel()

	// Arrange
	wantUsage := rate.Usage{
		Current:  2,
		Previous: 5,
		Start:    time.Unix(60, 0),
		Reset:    time.Unix(120, 0),
	}
	sut := ratetest.FixedCounter(wantUsage)
	ctx := context.Background()

	// Act
	usage, err := sut.Count(ctx, "key")

	// Assert
	if got, want := err, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("Counter(...).Count(...) = %v, want %v", got, want)
	}
	if got, want := usage, wantUsage; !cmp.Equal(got, want) {
		t.Errorf("Counter(...).Count(...) = diff (-want +got):\n%s", cmp.Diff(want, got))
	}
}

func TestMappedCounter(t *testing.T) {
	t.Parallel()

	recorded := rate.Usage{
		Current:  2,
		Previous: 5,
		Start:    time.Unix(60, 0),
		Reset:    time.Unix(120, 0),
	}
	testCases := []struct {
		name    string
		key     string
		want    rate.Usage
		wantErr error
	}{
		{
			name:    "KeyPresent",
			key:     "alice",
			want:    recorded,
			wantErr: nil,
		},
		{
			name:    "KeyAbsent",
			key:     "bob",
			want:    rate.Usage{},
			wantErr: cmpopts.AnyError,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := ratetest.MappedCounter{"alice": recorded}
			ctx := context.Background()

			// Act
			usage, err := sut.Count(ctx, tc.key)

			// Assert
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("MappedCounter.Count(...) = %v, want %v", got, want)
			}
			if got, want := usage, tc.want; !cmp.Equal(got, want) {
				t.Errorf("MappedCounter.Count(...) = diff (-want +got):\n%s", cmp.Diff(want, got))
			}
		})
	}
}

func TestErrCounter_Count_ReturnsErr(t *testing.T) {
	t.Parallel()

	// Arrange
	testErr := errors.New("test error")
	sut := ratetest.ErrCounter(testErr)
	ctx := context.Background()

	// Act
	usage, err := sut.Count(ctx, "key")

	// Assert
	if got, want := err, testErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("ErrCounter(...).Count(...) = %v, want %v", got, want)
	}
	if got, want := usage, (rate.Usage{}); !cmp.Equal(got, want) {
		t.Errorf("ErrCounter(...).Count(...) = diff (-want +got):\n%s", cmp.Diff(want, got))
	}
}
