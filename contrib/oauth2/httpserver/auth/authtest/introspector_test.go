package authtest_test

import (
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/bitwizeshift/go-http-middleware/contrib/oauth2/httpserver/auth"
	"github.com/bitwizeshift/go-http-middleware/contrib/oauth2/httpserver/auth/authtest"
)

func TestIntrospector(t *testing.T) {
	t.Parallel()

	// Arrange
	wantInfo := auth.TokenInfo{Active: true, Subject: "user-1"}
	sut := authtest.Introspector(wantInfo)
	ctx := t.Context()

	// Act
	info, err := sut.Introspect(ctx, "token")

	// Assert
	if got, want := err, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("Introspector(...).Introspect(...) error = %v, want %v", got, want)
	}
	if got, want := info, wantInfo; !cmp.Equal(got, want) {
		t.Errorf("Introspector(...).Introspect(...) mismatch (-want +got):\n%s", cmp.Diff(want, got))
	}
}

func TestErrIntrospector(t *testing.T) {
	t.Parallel()

	// Arrange
	errTest := errors.New("test error")
	sut := authtest.ErrIntrospector(errTest)
	ctx := t.Context()
	wantInfo := auth.TokenInfo{}

	// Act
	info, err := sut.Introspect(ctx, "token")

	// Assert
	if got, want := err, errTest; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("ErrIntrospector(...).Introspect(...) error = %v, want %v", got, want)
	}
	if got, want := info, wantInfo; !cmp.Equal(got, want) {
		t.Errorf("ErrIntrospector(...).Introspect(...) mismatch (-want +got):\n%s", cmp.Diff(want, got))
	}
}
