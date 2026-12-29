package auth_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/bitwizeshift/go-http-middleware/httpserver/auth"
	"github.com/bitwizeshift/go-http-middleware/httpserver/auth/authtest"
	"github.com/bitwizeshift/go-http-middleware/httpserver/auth/cred"
	"github.com/bitwizeshift/go-http-middleware/httpserver/auth/cred/credtest"
)

func TestToken(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		reader   cred.CredentialReader
		verifier auth.Verifier
		want     auth.Subject
		wantErr  error
	}{
		{
			name:     "CredentialReadAndVerified",
			reader:   credtest.StaticReader("token-value"),
			verifier: authtest.StaticVerifier(auth.Subject{ID: "user-1", Scopes: []string{"read"}}),
			want:     auth.Subject{ID: "user-1", Scopes: []string{"read"}},
			wantErr:  nil,
		}, {
			name:     "CredentialConveysScopeWithoutSubject",
			reader:   credtest.StaticReader("token-value"),
			verifier: authtest.StaticVerifier(auth.Subject{Scopes: []string{"read"}}),
			want:     auth.Subject{Scopes: []string{"read"}},
			wantErr:  nil,
		}, {
			name:     "CredentialNamesSubjectWithoutScope",
			reader:   credtest.StaticReader("token-value"),
			verifier: authtest.StaticVerifier(auth.Subject{ID: "user-1"}),
			want:     auth.Subject{ID: "user-1"},
			wantErr:  nil,
		}, {
			name:     "CredentialNotRead",
			reader:   credtest.ErrReader(cred.KindScheme, "Bearer", nil),
			verifier: authtest.StaticVerifier(auth.Subject{ID: "user-1"}),
			want:     auth.Subject{},
			wantErr:  auth.ErrUnauthenticated,
		}, {
			name:     "CredentialNotVerified",
			reader:   credtest.StaticReader("token-value"),
			verifier: authtest.ErrVerifier(errTest),
			want:     auth.Subject{},
			wantErr:  errTest,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := auth.TokenAuthenticator(tc.reader, tc.verifier)
			r := httptest.NewRequest(http.MethodGet, "/", nil)

			// Act
			subject, err := sut.Authenticate(r)

			// Assert
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("Authenticate(...) = %v, want %v", got, want)
			}
			if got, want := subject, tc.want; !cmp.Equal(got, want, cmpopts.EquateEmpty()) {
				t.Errorf("Authenticate(...) = %v, want %v; diff:\n%s", got, want, cmp.Diff(want, got, cmpopts.EquateEmpty()))
			}
		})
	}
}
