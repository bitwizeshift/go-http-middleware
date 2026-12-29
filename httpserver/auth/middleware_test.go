package auth_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/bitwizeshift/go-http-middleware/httpserver/auth"
	"github.com/bitwizeshift/go-http-middleware/httpserver/auth/authtest"
	"github.com/bitwizeshift/go-http-middleware/httpserver/auth/cred"
	"github.com/bitwizeshift/go-http-middleware/httpserver/auth/cred/credtest"
	"github.com/bitwizeshift/go-http-middleware/httpserver/httpservertest"
)

// subjectHandler returns a [http.Handler] that stores the [auth.Subject] of the
// request in subject, then writes body.
func subjectHandler(subject *auth.Subject, body string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*subject, _ = auth.SubjectFrom(r.Context())
		_, _ = w.Write([]byte(body))
	})
}

func statusBody(status int) string {
	return http.StatusText(status) + "\n"
}

func TestAuthenticate(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name           string
		authenticator  auth.Authenticator
		wantStatus     int
		wantBody       string
		wantChallenges []string
		wantSubject    auth.Subject
	}{
		{
			name:           "Authenticated",
			authenticator:  authtest.AuthenticateAs(auth.Subject{ID: "user-1", Scopes: []string{"read"}}),
			wantStatus:     http.StatusOK,
			wantBody:       "next",
			wantChallenges: nil,
			wantSubject:    auth.Subject{ID: "user-1", Scopes: []string{"read"}},
		}, {
			name: "SchemeCredentialMissing",
			authenticator: authtest.RejectAuthenticationWith(&cred.CredentialError{
				Kind:   cred.KindScheme,
				Field:  "Bearer",
				Reason: cred.ErrMissingHeader,
			}),
			wantStatus:     http.StatusUnauthorized,
			wantBody:       statusBody(http.StatusUnauthorized),
			wantChallenges: []string{"Bearer"},
			wantSubject:    auth.Subject{},
		}, {
			name: "WrappedSchemeCredentialMissing",
			authenticator: authtest.RejectAuthenticationWith(fmt.Errorf("authenticate: %w", &cred.CredentialError{
				Kind:   cred.KindScheme,
				Field:  "Bearer",
				Reason: cred.ErrMissingHeader,
			})),
			wantStatus:     http.StatusUnauthorized,
			wantBody:       statusBody(http.StatusUnauthorized),
			wantChallenges: []string{"Bearer"},
			wantSubject:    auth.Subject{},
		}, {
			name: "SchemeThenCookieMissing",
			authenticator: auth.TokenAuthenticator(
				cred.FirstCredential(
					credtest.ErrReader(cred.KindScheme, "Bearer", cred.ErrMissingHeader),
					credtest.ErrReader(cred.KindCookie, "session", http.ErrNoCookie),
				),
				authtest.StaticVerifier(auth.Subject{ID: "user-1"}),
			),
			wantStatus:     http.StatusUnauthorized,
			wantBody:       statusBody(http.StatusUnauthorized),
			wantChallenges: []string{"Bearer"},
			wantSubject:    auth.Subject{},
		}, {
			name: "CookieThenSchemeMissing",
			authenticator: auth.TokenAuthenticator(
				cred.FirstCredential(
					credtest.ErrReader(cred.KindCookie, "session", http.ErrNoCookie),
					credtest.ErrReader(cred.KindScheme, "Bearer", cred.ErrMissingHeader),
				),
				authtest.StaticVerifier(auth.Subject{ID: "user-1"}),
			),
			wantStatus:     http.StatusUnauthorized,
			wantBody:       statusBody(http.StatusUnauthorized),
			wantChallenges: []string{"Bearer"},
			wantSubject:    auth.Subject{},
		}, {
			name: "SeveralSchemesMissing",
			authenticator: auth.TokenAuthenticator(
				cred.FirstCredential(
					credtest.ErrReader(cred.KindScheme, "Basic", cred.ErrMissingHeader),
					credtest.ErrReader(cred.KindScheme, "Bearer", cred.ErrMissingHeader),
				),
				authtest.StaticVerifier(auth.Subject{ID: "user-1"}),
			),
			wantStatus:     http.StatusUnauthorized,
			wantBody:       statusBody(http.StatusUnauthorized),
			wantChallenges: []string{"Basic", "Bearer"},
			wantSubject:    auth.Subject{},
		}, {
			name: "UnnamedSchemeCredentialMissing",
			authenticator: authtest.RejectAuthenticationWith(&cred.CredentialError{
				Kind:   cred.KindScheme,
				Field:  "",
				Reason: cred.ErrMissingHeader,
			}),
			wantStatus:     http.StatusUnauthorized,
			wantBody:       statusBody(http.StatusUnauthorized),
			wantChallenges: nil,
			wantSubject:    auth.Subject{},
		}, {
			name: "HeaderCredentialMissing",
			authenticator: authtest.RejectAuthenticationWith(&cred.CredentialError{
				Kind:   cred.KindHeader,
				Field:  "X-Api-Key",
				Reason: cred.ErrMissingHeader,
			}),
			wantStatus:     http.StatusUnauthorized,
			wantBody:       statusBody(http.StatusUnauthorized),
			wantChallenges: nil,
			wantSubject:    auth.Subject{},
		}, {
			name:           "CredentialNotVerified",
			authenticator:  authtest.RejectAuthenticationWith(&auth.AuthenticationError{Err: errTest}),
			wantStatus:     http.StatusUnauthorized,
			wantBody:       statusBody(http.StatusUnauthorized),
			wantChallenges: nil,
			wantSubject:    auth.Subject{},
		}, {
			name:           "UnknownError",
			authenticator:  authtest.RejectAuthenticationWith(errTest),
			wantStatus:     http.StatusUnauthorized,
			wantBody:       statusBody(http.StatusUnauthorized),
			wantChallenges: nil,
			wantSubject:    auth.Subject{},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			var subject auth.Subject
			sut := auth.Authenticate(tc.authenticator).Chain(subjectHandler(&subject, "next"))
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			w := httptest.NewRecorder()

			// Act
			sut.ServeHTTP(w, r)
			body := w.Body.String()
			challenges := w.Header().Values("WWW-Authenticate")

			// Assert
			if got, want := w.Code, tc.wantStatus; !cmp.Equal(got, want) {
				t.Fatalf("Authenticate(...) status = %d, want %d", got, want)
			}
			if got, want := body, tc.wantBody; !cmp.Equal(got, want) {
				t.Errorf("Authenticate(...) body = %q, want %q", got, want)
			}
			if got, want := challenges, tc.wantChallenges; !cmp.Equal(got, want) {
				t.Errorf("Authenticate(...) challenges = %q, want %q", got, want)
			}
			if got, want := subject, tc.wantSubject; !cmp.Equal(got, want) {
				t.Errorf("Authenticate(...) subject mismatch (-want +got):\n%s", cmp.Diff(want, got))
			}
		})
	}
}

func TestAuthorize(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		ctx        context.Context
		authorizer auth.Authorizer
		wantStatus int
		wantBody   string
	}{
		{
			name:       "SubjectAdmitted",
			ctx:        contextWithSubject(t, auth.Subject{ID: "user-1", Scopes: []string{"read"}}),
			authorizer: auth.RequireScopes("read"),
			wantStatus: http.StatusOK,
			wantBody:   "next",
		}, {
			name:       "SubjectRefused",
			ctx:        contextWithSubject(t, auth.Subject{ID: "user-1"}),
			authorizer: auth.RequireScopes("read"),
			wantStatus: http.StatusForbidden,
			wantBody:   statusBody(http.StatusForbidden),
		}, {
			name:       "NoSubject",
			ctx:        t.Context(),
			authorizer: auth.RequireScopes("read"),
			wantStatus: http.StatusUnauthorized,
			wantBody:   statusBody(http.StatusUnauthorized),
		}, {
			name:       "NoSubjectNoRequirements",
			ctx:        t.Context(),
			authorizer: auth.RequireAll(),
			wantStatus: http.StatusUnauthorized,
			wantBody:   statusBody(http.StatusUnauthorized),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := auth.Authorize(tc.authorizer).Chain(httpservertest.BodyHandler("next"))
			r := httptest.NewRequestWithContext(tc.ctx, http.MethodGet, "/", nil)
			w := httptest.NewRecorder()

			// Act
			sut.ServeHTTP(w, r)
			body := w.Body.String()

			// Assert
			if got, want := w.Code, tc.wantStatus; !cmp.Equal(got, want) {
				t.Fatalf("Authorize(...) status = %d, want %d", got, want)
			}
			if got, want := body, tc.wantBody; !cmp.Equal(got, want) {
				t.Errorf("Authorize(...) body = %q, want %q", got, want)
			}
		})
	}
}
