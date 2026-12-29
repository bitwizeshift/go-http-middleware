package auth_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-cmp/cmp"

	gcpauth "github.com/bitwizeshift/go-http-middleware/contrib/gcp/httpserver/auth"
	"github.com/bitwizeshift/go-http-middleware/httpserver/httpservertest"
)

func statusBody(status int) string {
	return http.StatusText(status) + "\n"
}

func TestAuthenticateIAP(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name           string
		request        *http.Request
		wantStatus     int
		wantBody       string
		wantChallenges []string
	}{
		{
			name:           "TokenAbsent",
			request:        httptest.NewRequest(http.MethodGet, "/", nil),
			wantStatus:     http.StatusUnauthorized,
			wantBody:       statusBody(http.StatusUnauthorized),
			wantChallenges: nil,
		}, {
			name:           "TokenMalformed",
			request:        iapRequest(),
			wantStatus:     http.StatusUnauthorized,
			wantBody:       statusBody(http.StatusUnauthorized),
			wantChallenges: nil,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := gcpauth.AuthenticateIAP("audience").Chain(httpservertest.BodyHandler("next"))
			w := httptest.NewRecorder()

			// Act
			sut.ServeHTTP(w, tc.request)
			body := w.Body.String()
			challenges := w.Header().Values("WWW-Authenticate")

			// Assert
			if got, want := w.Code, tc.wantStatus; !cmp.Equal(got, want) {
				t.Fatalf("AuthenticateIAP(...) status = %d, want %d", got, want)
			}
			if got, want := body, tc.wantBody; !cmp.Equal(got, want) {
				t.Errorf("AuthenticateIAP(...) body = %q, want %q", got, want)
			}
			if got, want := challenges, tc.wantChallenges; !cmp.Equal(got, want) {
				t.Errorf("AuthenticateIAP(...) challenges = %q, want %q", got, want)
			}
		})
	}
}

func TestAuthenticateAPIGateway(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name           string
		request        *http.Request
		wantStatus     int
		wantBody       string
		wantChallenges []string
	}{
		{
			name:           "TokenAbsent",
			request:        httptest.NewRequest(http.MethodGet, "/", nil),
			wantStatus:     http.StatusUnauthorized,
			wantBody:       statusBody(http.StatusUnauthorized),
			wantChallenges: []string{"Bearer"},
		}, {
			name:           "TokenMalformed",
			request:        gatewayRequest(),
			wantStatus:     http.StatusUnauthorized,
			wantBody:       statusBody(http.StatusUnauthorized),
			wantChallenges: nil,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := gcpauth.AuthenticateAPIGateway("audience").Chain(httpservertest.BodyHandler("next"))
			w := httptest.NewRecorder()

			// Act
			sut.ServeHTTP(w, tc.request)
			body := w.Body.String()
			challenges := w.Header().Values("WWW-Authenticate")

			// Assert
			if got, want := w.Code, tc.wantStatus; !cmp.Equal(got, want) {
				t.Fatalf("AuthenticateAPIGateway(...) status = %d, want %d", got, want)
			}
			if got, want := body, tc.wantBody; !cmp.Equal(got, want) {
				t.Errorf("AuthenticateAPIGateway(...) body = %q, want %q", got, want)
			}
			if got, want := challenges, tc.wantChallenges; !cmp.Equal(got, want) {
				t.Errorf("AuthenticateAPIGateway(...) challenges = %q, want %q", got, want)
			}
		})
	}
}
