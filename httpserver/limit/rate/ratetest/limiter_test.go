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

func TestFixedLimiter_Limit_ReturnsDecision(t *testing.T) {
	t.Parallel()

	// Arrange
	wantDecision := rate.Decision{
		Allowed:   true,
		Limit:     10,
		Remaining: 4,
		Reset:     time.Unix(120, 0),
	}
	sut := ratetest.FixedLimiter(wantDecision)
	ctx := context.Background()

	// Act
	decision, err := sut.Limit(ctx, "key")

	// Assert
	if got, want := err, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("FixedLimiter(...).Limit(...) = %v, want %v", got, want)
	}
	if got, want := decision, wantDecision; !cmp.Equal(got, want) {
		t.Errorf("FixedLimiter(...).Limit(...) = diff (-want +got):\n%s", cmp.Diff(want, got))
	}
}

func TestAllowLimiter_Limit_Allows(t *testing.T) {
	t.Parallel()

	// Arrange
	sut := ratetest.AllowLimiter()
	ctx := context.Background()

	// Act
	decision, err := sut.Limit(ctx, "key")

	// Assert
	if got, want := err, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("AllowLimiter().Limit(...) = %v, want %v", got, want)
	}
	if got, want := decision.Allowed, true; !cmp.Equal(got, want) {
		t.Errorf("AllowLimiter().Limit(...).Allowed = %t, want %t", got, want)
	}
}

func TestDenyLimiter_Limit_Refuses(t *testing.T) {
	t.Parallel()

	// Arrange
	sut := ratetest.DenyLimiter()
	ctx := context.Background()

	// Act
	decision, err := sut.Limit(ctx, "key")

	// Assert
	if got, want := err, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("DenyLimiter().Limit(...) = %v, want %v", got, want)
	}
	if got, want := decision.Allowed, false; !cmp.Equal(got, want) {
		t.Errorf("DenyLimiter().Limit(...).Allowed = %t, want %t", got, want)
	}
}

func TestMappedLimiter(t *testing.T) {
	t.Parallel()

	allowed := rate.Decision{
		Allowed:   true,
		Limit:     10,
		Remaining: 4,
		Reset:     time.Unix(120, 0),
	}
	testCases := []struct {
		name    string
		key     string
		want    rate.Decision
		wantErr error
	}{
		{
			name:    "KeyPresent",
			key:     "alice",
			want:    allowed,
			wantErr: nil,
		},
		{
			name:    "KeyAbsent",
			key:     "bob",
			want:    rate.Decision{},
			wantErr: cmpopts.AnyError,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := ratetest.MappedLimiter{"alice": allowed}
			ctx := context.Background()

			// Act
			decision, err := sut.Limit(ctx, tc.key)

			// Assert
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("MappedLimiter.Limit(...) = %v, want %v", got, want)
			}
			if got, want := decision, tc.want; !cmp.Equal(got, want) {
				t.Errorf("MappedLimiter.Limit(...) = diff (-want +got):\n%s", cmp.Diff(want, got))
			}
		})
	}
}

func TestErrLimiter_Limit_ReturnsErr(t *testing.T) {
	t.Parallel()

	// Arrange
	testErr := errors.New("test error")
	sut := ratetest.ErrLimiter(testErr)
	ctx := context.Background()

	// Act
	decision, err := sut.Limit(ctx, "key")

	// Assert
	if got, want := err, testErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("ErrLimiter(...).Limit(...) = %v, want %v", got, want)
	}
	if got, want := decision, (rate.Decision{}); !cmp.Equal(got, want) {
		t.Errorf("ErrLimiter(...).Limit(...) = diff (-want +got):\n%s", cmp.Diff(want, got))
	}
}
