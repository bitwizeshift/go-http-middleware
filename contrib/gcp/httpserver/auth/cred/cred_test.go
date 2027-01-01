package cred_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-cmp/cmp"

	gcpcred "github.com/bitwizeshift/go-http-middleware/contrib/gcp/httpserver/auth/cred"
	"github.com/bitwizeshift/go-http-middleware/httpserver/auth/cred"
	"github.com/bitwizeshift/go-http-middleware/httpserver/auth/cred/credtest"
)

func requestWithHeader(name, value string) *http.Request {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set(name, value)
	return r
}

func TestIAPAssertion(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		request *http.Request
		want    cred.Credential
		wantErr error
	}{
		{
			name:    "HeaderPresent",
			request: requestWithHeader("X-Goog-IAP-JWT-Assertion", "token"),
			want:    "token",
			wantErr: nil,
		}, {
			name:    "HeaderAbsent",
			request: httptest.NewRequest(http.MethodGet, "/", nil),
			want:    "",
			wantErr: &cred.CredentialError{
				Kind:   cred.KindHeader,
				Field:  "X-Goog-IAP-JWT-Assertion",
				Reason: cred.ErrMissingHeader,
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := gcpcred.IAPAssertion()

			// Act
			credential, err := sut.ReadCredential(tc.request)

			// Assert
			opts := cmp.Options{credtest.CompareCredentialErrors()}
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, opts) {
				t.Fatalf("IAPAssertion().ReadCredential(...) error = %v, want %v", got, want)
			}
			if got, want := credential, tc.want; !cmp.Equal(got, want) {
				t.Errorf("IAPAssertion().ReadCredential(...) = %q, want %q", got, want)
			}
		})
	}
}

func TestAPIGatewayUserInfo(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		request *http.Request
		want    cred.Credential
		wantErr error
	}{
		{
			name:    "HeaderPresent",
			request: requestWithHeader("X-Apigateway-Api-Userinfo", "claims"),
			want:    "claims",
			wantErr: nil,
		}, {
			name:    "HeaderAbsent",
			request: httptest.NewRequest(http.MethodGet, "/", nil),
			want:    "",
			wantErr: &cred.CredentialError{
				Kind:   cred.KindHeader,
				Field:  "X-Apigateway-Api-Userinfo",
				Reason: cred.ErrMissingHeader,
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := gcpcred.APIGatewayUserInfo()

			// Act
			credential, err := sut.ReadCredential(tc.request)

			// Assert
			opts := cmp.Options{credtest.CompareCredentialErrors()}
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, opts) {
				t.Fatalf("APIGatewayUserInfo().ReadCredential(...) error = %v, want %v", got, want)
			}
			if got, want := credential, tc.want; !cmp.Equal(got, want) {
				t.Errorf("APIGatewayUserInfo().ReadCredential(...) = %q, want %q", got, want)
			}
		})
	}
}

func TestCloudEndpointsUserInfo(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		header  http.Header
		want    cred.Credential
		wantErr error
	}{
		{
			name: "HeaderPresent",
			header: http.Header{
				"X-Endpoint-Api-Userinfo": {"claims"},
			},
			want:    "claims",
			wantErr: nil,
		}, {
			name:   "HeaderAbsent",
			header: http.Header{},
			want:   "",
			wantErr: &cred.CredentialError{
				Kind:   cred.KindHeader,
				Field:  "X-Endpoint-API-UserInfo",
				Reason: cred.ErrMissingHeader,
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := gcpcred.CloudEndpointsUserInfo()
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.Header = tc.header

			// Act
			credential, err := sut.ReadCredential(r)

			// Assert
			opts := cmp.Options{credtest.CompareCredentialErrors()}
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, opts) {
				t.Fatalf("CloudEndpointsUserInfo().ReadCredential(...) error = %v, want %v", got, want)
			}
			if got, want := credential, tc.want; !cmp.Equal(got, want) {
				t.Errorf("CloudEndpointsUserInfo().ReadCredential(...) = %q, want %q", got, want)
			}
		})
	}
}
