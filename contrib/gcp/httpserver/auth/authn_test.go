package auth_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"google.golang.org/api/idtoken"

	gcpauth "github.com/bitwizeshift/go-http-middleware/contrib/gcp/httpserver/auth"
	gcpauthtest "github.com/bitwizeshift/go-http-middleware/contrib/gcp/httpserver/auth/authtest"
	"github.com/bitwizeshift/go-http-middleware/httpserver/auth"
	"github.com/bitwizeshift/go-http-middleware/httpserver/auth/authtest"
	"github.com/bitwizeshift/go-http-middleware/httpserver/auth/cred"
)

func requestWithHeader(name, value string) *http.Request {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set(name, value)
	return r
}

func iapRequest() *http.Request {
	return requestWithHeader("X-Goog-IAP-JWT-Assertion", "iap-token")
}

func gatewayRequest() *http.Request {
	return requestWithHeader("Authorization", "Bearer gateway-token")
}

func gatewayRequestWithUserInfo(userInfo string) *http.Request {
	r := gatewayRequest()
	r.Header.Set("X-Apigateway-Api-Userinfo", userInfo)
	return r
}

func iapPayloadWithClaims(claims map[string]any) *idtoken.Payload {
	payload := payloadFrom(gcpauth.IAPIssuer)
	payload.Claims = claims
	return payload
}

func TestIAPClaimsFrom(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		subject auth.Subject
		want    gcpauth.IAPClaims
		wantOK  bool
	}{
		{
			name:    "ClaimsPresent",
			subject: auth.Subject{Details: gcpauth.IAPClaims{Email: "user@example.com"}},
			want:    gcpauth.IAPClaims{Email: "user@example.com"},
			wantOK:  true,
		}, {
			name:    "NoDetails",
			subject: auth.Subject{ID: "user-1"},
			want:    gcpauth.IAPClaims{},
			wantOK:  false,
		}, {
			name:    "OtherDetails",
			subject: auth.Subject{Details: gcpauth.UserInfoClaims{"email": "user@example.com"}},
			want:    gcpauth.IAPClaims{},
			wantOK:  false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			subject := tc.subject

			// Act
			claims, ok := gcpauth.IAPClaimsFrom(subject)

			// Assert
			if got, want := ok, tc.wantOK; !cmp.Equal(got, want) {
				t.Fatalf("IAPClaimsFrom(...) ok = %t, want %t", got, want)
			}
			if got, want := claims, tc.want; !cmp.Equal(got, want) {
				t.Errorf("IAPClaimsFrom(...) mismatch (-want +got):\n%s", cmp.Diff(want, got))
			}
		})
	}
}

func TestIAPAuthenticator_Authenticate(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		audience  string
		validator gcpauth.Validator
		request   *http.Request
		want      auth.Subject
		wantErr   error
	}{
		{
			name:     "TokenWithClaims",
			audience: "",
			validator: fixedValidator(iapPayloadWithClaims(map[string]any{
				"email":           "user@example.com",
				"hd":              "example.com",
				"identity_source": "GOOGLE",
				"google": map[string]any{
					"access_levels": []any{"level-1", "level-2"},
				},
			})),
			request: iapRequest(),
			want: auth.Subject{
				ID: "user-1",
				Details: gcpauth.IAPClaims{
					Email:          "user@example.com",
					HostedDomain:   "example.com",
					IdentitySource: "GOOGLE",
					AccessLevels:   []string{"level-1", "level-2"},
				},
			},
			wantErr: nil,
		}, {
			name:      "TokenWithoutClaims",
			audience:  "",
			validator: fixedValidator(iapPayloadWithClaims(nil)),
			request:   iapRequest(),
			want:      auth.Subject{ID: "user-1", Details: gcpauth.IAPClaims{}},
			wantErr:   nil,
		}, {
			name:     "TokenWithMalformedClaims",
			audience: "",
			validator: fixedValidator(iapPayloadWithClaims(map[string]any{
				"email":           float64(1),
				"hd":              float64(2),
				"identity_source": float64(3),
				"google":          "level-1",
			})),
			request: iapRequest(),
			want:    auth.Subject{ID: "user-1", Details: gcpauth.IAPClaims{}},
			wantErr: nil,
		}, {
			name:     "AccessLevelNotString",
			audience: "",
			validator: fixedValidator(iapPayloadWithClaims(map[string]any{
				"google": map[string]any{
					"access_levels": []any{"level-1", float64(2)},
				},
			})),
			request: iapRequest(),
			want: auth.Subject{
				ID:      "user-1",
				Details: gcpauth.IAPClaims{AccessLevels: []string{"level-1"}},
			},
			wantErr: nil,
		}, {
			name:      "TokenAndAudienceForwarded",
			audience:  "audience",
			validator: exactValidator(payloadFrom(gcpauth.IAPIssuer), "iap-token", "audience"),
			request:   iapRequest(),
			want:      auth.Subject{ID: "user-1", Details: gcpauth.IAPClaims{}},
			wantErr:   nil,
		}, {
			name:      "TokenNotIssuedByIAP",
			audience:  "",
			validator: fixedValidator(payloadFrom(googleIssuer)),
			request:   iapRequest(),
			want:      auth.Subject{},
			wantErr:   &auth.AuthenticationError{Err: gcpauth.ErrIssuer},
		}, {
			name:      "TokenRejected",
			audience:  "",
			validator: errValidator(errTest),
			request:   iapRequest(),
			want:      auth.Subject{},
			wantErr:   &auth.AuthenticationError{Err: errTest},
		}, {
			name:      "TokenAbsent",
			audience:  "",
			validator: fixedValidator(payloadFrom(gcpauth.IAPIssuer)),
			request:   httptest.NewRequest(http.MethodGet, "/", nil),
			want:      auth.Subject{},
			wantErr:   &auth.AuthenticationError{Err: cred.ErrMissingHeader},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := &gcpauth.IAPAuthenticator{
				Audience:  tc.audience,
				Validator: tc.validator,
			}

			// Act
			subject, err := sut.Authenticate(tc.request)

			// Assert
			opts := cmp.Options{authtest.CompareAuthenticationErrors()}
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, opts) {
				t.Fatalf("IAPAuthenticator.Authenticate(...) error = %v, want %v", got, want)
			}
			if got, want := subject, tc.want; !cmp.Equal(got, want) {
				t.Errorf("IAPAuthenticator.Authenticate(...) mismatch (-want +got):\n%s", cmp.Diff(want, got))
			}
		})
	}
}

func TestAPIGatewayAuthenticator_Authenticate(t *testing.T) {
	t.Parallel()

	userInfo := gcpauthtest.UserInfo(t, map[string]any{
		"sub":   "user-1",
		"scope": "read",
	})
	testCases := []struct {
		name      string
		audience  string
		validator gcpauth.Validator
		request   *http.Request
		want      auth.Subject
		wantErr   error
	}{
		{
			name:      "GatewayAndUserAccepted",
			audience:  "",
			validator: fixedValidator(payloadFrom(googleIssuer)),
			request:   gatewayRequestWithUserInfo(userInfo),
			want: auth.Subject{
				ID:      "user-1",
				Scopes:  []string{"read"},
				Details: gcpauth.UserInfoClaims{"sub": "user-1", "scope": "read"},
			},
			wantErr: nil,
		}, {
			name:      "TokenAndAudienceForwarded",
			audience:  "audience",
			validator: exactValidator(payloadFrom(googleIssuer), "gateway-token", "audience"),
			request:   gatewayRequestWithUserInfo(userInfo),
			want: auth.Subject{
				ID:      "user-1",
				Scopes:  []string{"read"},
				Details: gcpauth.UserInfoClaims{"sub": "user-1", "scope": "read"},
			},
			wantErr: nil,
		}, {
			name:      "GatewayTokenNotIssuedByGoogle",
			audience:  "",
			validator: fixedValidator(payloadFrom(gcpauth.IAPIssuer)),
			request:   gatewayRequestWithUserInfo(userInfo),
			want:      auth.Subject{},
			wantErr:   gcpauth.ErrIssuer,
		}, {
			name:      "GatewayTokenRejected",
			audience:  "",
			validator: errValidator(errTest),
			request:   gatewayRequestWithUserInfo(userInfo),
			want:      auth.Subject{},
			wantErr:   errTest,
		}, {
			name:      "GatewayTokenAbsent",
			audience:  "",
			validator: fixedValidator(payloadFrom(googleIssuer)),
			request:   requestWithHeader("X-Apigateway-Api-Userinfo", userInfo),
			want:      auth.Subject{},
			wantErr:   cred.ErrMissingHeader,
		}, {
			name:      "UserInfoAbsent",
			audience:  "",
			validator: fixedValidator(payloadFrom(googleIssuer)),
			request:   gatewayRequest(),
			want:      auth.Subject{},
			wantErr:   cred.ErrMissingHeader,
		}, {
			name:      "UserInfoMalformed",
			audience:  "",
			validator: fixedValidator(payloadFrom(googleIssuer)),
			request:   gatewayRequestWithUserInfo("not base64!"),
			want:      auth.Subject{},
			wantErr:   gcpauth.ErrMalformedUserInfo,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := &gcpauth.APIGatewayAuthenticator{
				Audience:  tc.audience,
				Validator: tc.validator,
			}

			// Act
			subject, err := sut.Authenticate(tc.request)

			// Assert
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("APIGatewayAuthenticator.Authenticate(...) error = %v, want %v", got, want)
			}
			if got, want := subject, tc.want; !cmp.Equal(got, want) {
				t.Errorf("APIGatewayAuthenticator.Authenticate(...) mismatch (-want +got):\n%s", cmp.Diff(want, got))
			}
		})
	}
}

func TestCloudEndpointsAuthenticator_Authenticate(t *testing.T) {
	t.Parallel()

	proxyPayload := gcpauthtest.GooglePayload("proxy-1")
	userInfo := gcpauthtest.UserInfo(t, map[string]any{
		"sub":   "user-1",
		"scope": "read",
	})
	userInfoWithoutSubject := gcpauthtest.UserInfo(t, map[string]any{
		"scope": "read",
	})

	testCases := []struct {
		name           string
		audience       string
		serviceAccount string
		validator      gcpauth.Validator
		header         http.Header
		want           auth.Subject
		wantErr        error
	}{
		{
			name:           "ProxyAndUserAccepted",
			audience:       "audience",
			serviceAccount: "proxy-1",
			validator:      exactValidator(proxyPayload, "proxy-token", "audience"),
			header: http.Header{
				"Authorization":           {"Bearer proxy-token"},
				"X-Endpoint-Api-Userinfo": {userInfo},
			},
			want: auth.Subject{
				ID:     "user-1",
				Scopes: []string{"read"},
				Details: gcpauth.UserInfoClaims{
					"sub":   "user-1",
					"scope": "read",
				},
			},
			wantErr: nil,
		}, {
			name:           "ProxyAccountDoesNotMatch",
			audience:       "audience",
			serviceAccount: "proxy-2",
			validator:      fixedValidator(proxyPayload),
			header: http.Header{
				"Authorization":           {"Bearer proxy-token"},
				"X-Endpoint-Api-Userinfo": {userInfo},
			},
			want:    auth.Subject{},
			wantErr: gcpauth.ErrServiceAccount,
		}, {
			name:           "EmptyAudience",
			audience:       "",
			serviceAccount: "proxy-1",
			validator:      fixedValidator(proxyPayload),
			header: http.Header{
				"Authorization":           {"Bearer proxy-token"},
				"X-Endpoint-Api-Userinfo": {userInfo},
			},
			want:    auth.Subject{},
			wantErr: gcpauth.ErrMissingAudience,
		}, {
			name:           "ProxyTokenRejected",
			audience:       "audience",
			serviceAccount: "proxy-1",
			validator:      errValidator(errTest),
			header: http.Header{
				"Authorization":           {"Bearer proxy-token"},
				"X-Endpoint-Api-Userinfo": {userInfo},
			},
			want:    auth.Subject{},
			wantErr: errTest,
		}, {
			name:           "ProxyTokenAbsent",
			audience:       "audience",
			serviceAccount: "proxy-1",
			validator:      fixedValidator(proxyPayload),
			header: http.Header{
				"X-Endpoint-Api-Userinfo": {userInfo},
			},
			want:    auth.Subject{},
			wantErr: cred.ErrMissingHeader,
		}, {
			name:           "UserInfoAbsent",
			audience:       "audience",
			serviceAccount: "proxy-1",
			validator:      fixedValidator(proxyPayload),
			header: http.Header{
				"Authorization": {"Bearer proxy-token"},
			},
			want:    auth.Subject{},
			wantErr: cred.ErrMissingHeader,
		}, {
			name:           "UserInfoMalformed",
			audience:       "audience",
			serviceAccount: "proxy-1",
			validator:      fixedValidator(proxyPayload),
			header: http.Header{
				"Authorization":           {"Bearer proxy-token"},
				"X-Endpoint-Api-Userinfo": {"not base64!"},
			},
			want:    auth.Subject{},
			wantErr: gcpauth.ErrMalformedUserInfo,
		}, {
			name:           "UserInfoWithoutSubject",
			audience:       "audience",
			serviceAccount: "proxy-1",
			validator:      fixedValidator(proxyPayload),
			header: http.Header{
				"Authorization":           {"Bearer proxy-token"},
				"X-Endpoint-Api-Userinfo": {userInfoWithoutSubject},
			},
			want:    auth.Subject{},
			wantErr: gcpauth.ErrMalformedUserInfo,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := &gcpauth.CloudEndpointsAuthenticator{
				Audience:       tc.audience,
				ServiceAccount: tc.serviceAccount,
				Validator:      tc.validator,
			}
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.Header = tc.header

			// Act
			subject, err := sut.Authenticate(r)

			// Assert
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("CloudEndpointsAuthenticator.Authenticate(...) error = %v, want %v", got, want)
			}
			if got, want := subject, tc.want; !cmp.Equal(got, want) {
				t.Errorf("CloudEndpointsAuthenticator.Authenticate(...) mismatch (-want +got):\n%s", cmp.Diff(want, got))
			}
		})
	}
}
