package rate_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/bitwizeshift/go-http-middleware/httpserver/limit/rate"
)

func TestLimiterFunc_Limit_CallsFunc(t *testing.T) {
	t.Parallel()

	// Arrange
	wantDecision := rate.Decision{
		Allowed:   true,
		Limit:     10,
		Remaining: 9,
		Reset:     time.Unix(60, 0),
	}
	sut := rate.LimiterFunc(func(context.Context, string) (rate.Decision, error) {
		return wantDecision, nil
	})
	ctx := context.Background()

	// Act
	decision, err := sut.Limit(ctx, "key")

	// Assert
	if got, want := err, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("LimiterFunc.Limit(...) = %v, want %v", got, want)
	}
	if got, want := decision, wantDecision; !cmp.Equal(got, want) {
		t.Errorf("LimiterFunc.Limit(...) = diff (-want +got):\n%s", cmp.Diff(want, got))
	}
}
