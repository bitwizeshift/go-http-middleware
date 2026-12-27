package rate_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/bitwizeshift/go-http-middleware/httpserver/limit/rate"
)

func TestCounterFunc_Count_CallsFunc(t *testing.T) {
	t.Parallel()

	// Arrange
	wantUsage := rate.Usage{
		Current:  1,
		Previous: 0,
		Start:    time.Unix(0, 0),
		Reset:    time.Unix(60, 0),
	}
	sut := rate.CounterFunc(func(context.Context, string) (rate.Usage, error) {
		return wantUsage, nil
	})
	ctx := context.Background()

	// Act
	usage, err := sut.Count(ctx, "key")

	// Assert
	if got, want := err, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("CounterFunc.Count(...) = %v, want %v", got, want)
	}
	if got, want := usage, wantUsage; !cmp.Equal(got, want) {
		t.Errorf("CounterFunc.Count(...) = diff (-want +got):\n%s", cmp.Diff(want, got))
	}
}
