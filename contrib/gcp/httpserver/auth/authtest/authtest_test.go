package authtest_test

import (
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"google.golang.org/api/idtoken"

	gcpauth "github.com/bitwizeshift/go-http-middleware/contrib/gcp/httpserver/auth"
	gcpauthtest "github.com/bitwizeshift/go-http-middleware/contrib/gcp/httpserver/auth/authtest"
	"github.com/bitwizeshift/go-http-middleware/httpserver/auth"
)

var errTest = errors.New("test error")

func iapRequest() *http.Request {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("X-Goog-IAP-JWT-Assertion", "token")
	return r
}

func gatewayRequest(userInfo string) *http.Request {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("Authorization", "Bearer token")
	r.Header.Set("X-Apigateway-Api-Userinfo", userInfo)
	return r
}

func TestIDTokenVerifier(t *testing.T) {
	t.Parallel()

	// Arrange
	sut := gcpauthtest.IDTokenVerifier(&idtoken.Payload{Issuer: "issuer", Subject: "user-1"})
	ctx := t.Context()
	wantPayload := &idtoken.Payload{Issuer: "issuer", Subject: "user-1"}

	// Act
	payload, err := sut.VerifyPayload(ctx, "token")

	// Assert
	if got, want := err, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("IDTokenVerifier(...).VerifyPayload(...) error = %v, want %v", got, want)
	}
	if got, want := payload, wantPayload; !cmp.Equal(got, want) {
		t.Errorf("IDTokenVerifier(...).VerifyPayload(...) mismatch (-want +got):\n%s", cmp.Diff(want, got))
	}
}

func TestErrIDTokenVerifier(t *testing.T) {
	t.Parallel()

	// Arrange
	sut := gcpauthtest.ErrIDTokenVerifier(errTest)
	ctx := t.Context()
	var wantPayload *idtoken.Payload

	// Act
	payload, err := sut.VerifyPayload(ctx, "token")

	// Assert
	if got, want := err, errTest; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("ErrIDTokenVerifier(...).VerifyPayload(...) error = %v, want %v", got, want)
	}
	if got, want := payload, wantPayload; !cmp.Equal(got, want) {
		t.Errorf("ErrIDTokenVerifier(...).VerifyPayload(...) mismatch (-want +got):\n%s", cmp.Diff(want, got))
	}
}

func TestIAPAuthenticator(t *testing.T) {
	t.Parallel()

	// Arrange
	sut := gcpauthtest.IAPAuthenticator(gcpauthtest.IAPPayload("user-1"))
	r := iapRequest()
	wantSubject := auth.Subject{ID: "user-1", Details: gcpauth.IAPClaims{}}

	// Act
	subject, err := sut.Authenticate(r)

	// Assert
	if got, want := err, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("IAPAuthenticator(...).Authenticate(...) error = %v, want %v", got, want)
	}
	if got, want := subject, wantSubject; !cmp.Equal(got, want) {
		t.Errorf("IAPAuthenticator(...).Authenticate(...) mismatch (-want +got):\n%s", cmp.Diff(want, got))
	}
}

func TestErrIAPAuthenticator(t *testing.T) {
	t.Parallel()

	// Arrange
	sut := gcpauthtest.ErrIAPAuthenticator(errTest)
	r := iapRequest()
	wantSubject := auth.Subject{}

	// Act
	subject, err := sut.Authenticate(r)

	// Assert
	if got, want := err, errTest; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("ErrIAPAuthenticator(...).Authenticate(...) error = %v, want %v", got, want)
	}
	if got, want := subject, wantSubject; !cmp.Equal(got, want) {
		t.Errorf("ErrIAPAuthenticator(...).Authenticate(...) mismatch (-want +got):\n%s", cmp.Diff(want, got))
	}
}

func TestAPIGatewayAuthenticator(t *testing.T) {
	t.Parallel()

	// Arrange
	sut := gcpauthtest.APIGatewayAuthenticator(gcpauthtest.GooglePayload("gateway"))
	r := gatewayRequest(gcpauthtest.UserInfo(t, map[string]any{"sub": "user-1"}))
	wantSubject := auth.Subject{
		ID:      "user-1",
		Details: gcpauth.UserInfoClaims{"sub": "user-1"},
	}

	// Act
	subject, err := sut.Authenticate(r)

	// Assert
	if got, want := err, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("APIGatewayAuthenticator(...).Authenticate(...) error = %v, want %v", got, want)
	}
	if got, want := subject, wantSubject; !cmp.Equal(got, want) {
		t.Errorf("APIGatewayAuthenticator(...).Authenticate(...) mismatch (-want +got):\n%s", cmp.Diff(want, got))
	}
}

func TestErrAPIGatewayAuthenticator(t *testing.T) {
	t.Parallel()

	// Arrange
	sut := gcpauthtest.ErrAPIGatewayAuthenticator(errTest)
	r := gatewayRequest(gcpauthtest.UserInfo(t, map[string]any{"sub": "user-1"}))
	wantSubject := auth.Subject{}

	// Act
	subject, err := sut.Authenticate(r)

	// Assert
	if got, want := err, errTest; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("ErrAPIGatewayAuthenticator(...).Authenticate(...) error = %v, want %v", got, want)
	}
	if got, want := subject, wantSubject; !cmp.Equal(got, want) {
		t.Errorf("ErrAPIGatewayAuthenticator(...).Authenticate(...) mismatch (-want +got):\n%s", cmp.Diff(want, got))
	}
}

func TestIAPPayload(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		// Arrange
		now := time.Now()
		wantPayload := &idtoken.Payload{
			Issuer:   gcpauth.IAPIssuer,
			Subject:  "user-1",
			IssuedAt: now.Unix(),
			Expires:  now.Add(time.Hour).Unix(),
		}

		// Act
		payload := gcpauthtest.IAPPayload("user-1")

		// Assert
		if got, want := payload, wantPayload; !cmp.Equal(got, want) {
			t.Errorf("IAPPayload(...) mismatch (-want +got):\n%s", cmp.Diff(want, got))
		}
	})
}

func TestGooglePayload(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		// Arrange
		now := time.Now()
		wantPayload := &idtoken.Payload{
			Issuer:   "https://accounts.google.com",
			Subject:  "user-1",
			IssuedAt: now.Unix(),
			Expires:  now.Add(time.Hour).Unix(),
		}

		// Act
		payload := gcpauthtest.GooglePayload("user-1")

		// Assert
		if got, want := payload, wantPayload; !cmp.Equal(got, want) {
			t.Errorf("GooglePayload(...) mismatch (-want +got):\n%s", cmp.Diff(want, got))
		}
	})
}

func TestUserInfo(t *testing.T) {
	t.Parallel()

	// Arrange
	claims := map[string]any{"sub": "user-1", "scope": "read"}
	wantEncoded := base64.RawURLEncoding.EncodeToString([]byte(`{"scope":"read","sub":"user-1"}`))

	// Act
	encoded := gcpauthtest.UserInfo(t, claims)

	// Assert
	if got, want := encoded, wantEncoded; !cmp.Equal(got, want) {
		t.Errorf("UserInfo(...) = %q, want %q", got, want)
	}
}
