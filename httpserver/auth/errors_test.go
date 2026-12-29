package auth_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/bitwizeshift/go-http-middleware/httpserver/auth"
)

var errTest = errors.New("test error")

func TestAuthenticationError(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		sut  *auth.AuthenticationError
		want []string
	}{
		{
			name: "WithSchemeAndCause",
			sut:  &auth.AuthenticationError{Scheme: "Bearer", Err: errTest},
			want: []string{"bearer", "unauthenticated", "test error"},
		}, {
			name: "WithSchemOnly",
			sut:  &auth.AuthenticationError{Scheme: "Bearer"},
			want: []string{"bearer", "unauthenticated"},
		}, {
			name: "WithNeither",
			sut:  &auth.AuthenticationError{},
			want: []string{"unauthenticated"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := tc.sut

			// Act
			message := sut.Error()

			// Assert
			for _, substring := range tc.want {
				if got, want := strings.Contains(message, substring), true; got != want {
					t.Errorf("AuthenticationError.Error() = %q, want containing %q", message, substring)
				}
			}
		})
	}
}

func TestAuthorizationError(t *testing.T) {
	t.Parallel()

	// Arrange
	sut := &auth.AuthorizationError{
		Requirement: "scope",
		Required:    []string{"admin:write"},
		Actual:      []string{"admin:read"},
	}

	// Act
	message := sut.Error()

	// Assert
	for _, substring := range []string{"scope", "admin:write", "unauthorized"} {
		if got, want := strings.Contains(message, substring), true; got != want {
			t.Errorf("AuthorizationError.Error() = %q, want containing %q", message, substring)
		}
	}
}
