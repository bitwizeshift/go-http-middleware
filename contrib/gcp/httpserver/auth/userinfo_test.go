package auth_test

import (
	"encoding/base64"
	"testing"

	"github.com/google/go-cmp/cmp"

	gcpauth "github.com/bitwizeshift/go-http-middleware/contrib/gcp/httpserver/auth"
	"github.com/bitwizeshift/go-http-middleware/httpserver/auth"
	"github.com/bitwizeshift/go-http-middleware/httpserver/auth/authtest"
	"github.com/bitwizeshift/go-http-middleware/httpserver/auth/cred"
)

func encodeUserInfo(encoding *base64.Encoding, content string) cred.Credential {
	return cred.Credential(encoding.EncodeToString([]byte(content)))
}

func TestUserInfoClaimsFrom(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		subject auth.Subject
		want    gcpauth.UserInfoClaims
		wantOK  bool
	}{
		{
			name:    "ClaimsPresent",
			subject: auth.Subject{Details: gcpauth.UserInfoClaims{"sub": "user-1"}},
			want:    gcpauth.UserInfoClaims{"sub": "user-1"},
			wantOK:  true,
		}, {
			name:    "NoDetails",
			subject: auth.Subject{ID: "user-1"},
			want:    nil,
			wantOK:  false,
		}, {
			name:    "OtherDetails",
			subject: auth.Subject{Details: gcpauth.IAPClaims{Email: "user@example.com"}},
			want:    nil,
			wantOK:  false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			subject := tc.subject

			// Act
			claims, ok := gcpauth.UserInfoClaimsFrom(subject)

			// Assert
			if got, want := ok, tc.wantOK; !cmp.Equal(got, want) {
				t.Fatalf("UserInfoClaimsFrom(...) ok = %t, want %t", got, want)
			}
			if got, want := claims, tc.want; !cmp.Equal(got, want) {
				t.Errorf("UserInfoClaimsFrom(...) mismatch (-want +got):\n%s", cmp.Diff(want, got))
			}
		})
	}
}

func TestUserInfoVerifier_Verify(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		credential cred.Credential
		want       auth.Subject
		wantErr    error
	}{
		{
			name:       "SubjectAndScopes",
			credential: encodeUserInfo(base64.RawURLEncoding, `{"sub":"user-1","scope":"read write"}`),
			want: auth.Subject{
				ID:      "user-1",
				Scopes:  []string{"read", "write"},
				Details: gcpauth.UserInfoClaims{"sub": "user-1", "scope": "read write"},
			},
			wantErr: nil,
		}, {
			name:       "PaddedEncoding",
			credential: encodeUserInfo(base64.URLEncoding, `{"sub":"user-1"}`),
			want: auth.Subject{
				ID:      "user-1",
				Details: gcpauth.UserInfoClaims{"sub": "user-1"},
			},
			wantErr: nil,
		}, {
			name:       "NoSubject",
			credential: encodeUserInfo(base64.RawURLEncoding, `{"scope":"read"}`),
			want: auth.Subject{
				Scopes:  []string{"read"},
				Details: gcpauth.UserInfoClaims{"scope": "read"},
			},
			wantErr: nil,
		}, {
			name:       "SubjectNotString",
			credential: encodeUserInfo(base64.RawURLEncoding, `{"sub":123}`),
			want: auth.Subject{
				Details: gcpauth.UserInfoClaims{"sub": float64(123)},
			},
			wantErr: nil,
		}, {
			name:       "NoScopes",
			credential: encodeUserInfo(base64.RawURLEncoding, `{"sub":"user-1"}`),
			want: auth.Subject{
				ID:      "user-1",
				Details: gcpauth.UserInfoClaims{"sub": "user-1"},
			},
			wantErr: nil,
		}, {
			name:       "ScopesFromSCP",
			credential: encodeUserInfo(base64.RawURLEncoding, `{"scp":["read","write"]}`),
			want: auth.Subject{
				Scopes:  []string{"read", "write"},
				Details: gcpauth.UserInfoClaims{"scp": []any{"read", "write"}},
			},
			wantErr: nil,
		}, {
			name:       "SCPContainsNonString",
			credential: encodeUserInfo(base64.RawURLEncoding, `{"scp":["read",1]}`),
			want: auth.Subject{
				Scopes:  []string{"read"},
				Details: gcpauth.UserInfoClaims{"scp": []any{"read", float64(1)}},
			},
			wantErr: nil,
		}, {
			name:       "SCPNotArray",
			credential: encodeUserInfo(base64.RawURLEncoding, `{"scp":"read"}`),
			want: auth.Subject{
				Details: gcpauth.UserInfoClaims{"scp": "read"},
			},
			wantErr: nil,
		}, {
			name:       "ScopePreferredOverSCP",
			credential: encodeUserInfo(base64.RawURLEncoding, `{"scope":"read","scp":["write"]}`),
			want: auth.Subject{
				Scopes:  []string{"read"},
				Details: gcpauth.UserInfoClaims{"scope": "read", "scp": []any{"write"}},
			},
			wantErr: nil,
		}, {
			name:       "NotBase64",
			credential: "not base64!",
			want:       auth.Subject{},
			wantErr:    &auth.AuthenticationError{Err: gcpauth.ErrMalformedUserInfo},
		}, {
			name:       "NotJSON",
			credential: encodeUserInfo(base64.RawURLEncoding, "not json"),
			want:       auth.Subject{},
			wantErr:    &auth.AuthenticationError{Err: gcpauth.ErrMalformedUserInfo},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := &gcpauth.UserInfoVerifier{}
			ctx := t.Context()

			// Act
			subject, err := sut.Verify(ctx, tc.credential)

			// Assert
			opts := cmp.Options{authtest.CompareAuthenticationErrors()}
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, opts) {
				t.Fatalf("UserInfoVerifier.Verify(...) error = %v, want %v", got, want)
			}
			if got, want := subject, tc.want; !cmp.Equal(got, want) {
				t.Errorf("UserInfoVerifier.Verify(...) mismatch (-want +got):\n%s", cmp.Diff(want, got))
			}
		})
	}
}
