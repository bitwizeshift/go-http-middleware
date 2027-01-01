package auth_test

import (
	"context"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"google.golang.org/api/idtoken"

	gcpauth "github.com/bitwizeshift/go-http-middleware/contrib/gcp/httpserver/auth"
)

func TestValidatorFunc_Validate(t *testing.T) {
	t.Parallel()

	// Arrange
	sut := gcpauth.ValidatorFunc(func(_ context.Context, idToken, audience string) (*idtoken.Payload, error) {
		return &idtoken.Payload{Subject: idToken, Audience: audience}, nil
	})
	ctx := t.Context()
	wantPayload := &idtoken.Payload{
		Subject:  "token",
		Audience: "audience",
	}

	// Act
	payload, err := sut.Validate(ctx, "token", "audience")

	// Assert
	if got, want := err, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("ValidatorFunc.Validate(...) error = %v, want %v", got, want)
	}
	if got, want := payload, wantPayload; !cmp.Equal(got, want) {
		t.Errorf("ValidatorFunc.Validate(...) mismatch (-want +got):\n%s", cmp.Diff(want, got))
	}
}
