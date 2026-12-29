package auth_test

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/go-cmp/cmp"

	jwtauth "github.com/bitwizeshift/go-http-middleware/contrib/jwt/httpserver/auth"
	"github.com/bitwizeshift/go-http-middleware/httpserver/auth"
	"github.com/bitwizeshift/go-http-middleware/httpserver/auth/authtest"
	"github.com/bitwizeshift/go-http-middleware/httpserver/auth/cred"
)

var (
	primaryKey   = []byte("primary-key")
	secondaryKey = []byte("secondary-key")
)

func keySource() jwtauth.KeySource {
	return jwtauth.StaticKeys(map[string]any{
		"primary":   primaryKey,
		"secondary": secondaryKey,
	})
}

// numericDate returns t as the value that a decoded JWT date claim holds.
func numericDate(t time.Time) float64 {
	return float64(t.Unix())
}

func signToken(t *testing.T, kid string, key []byte, claims jwt.MapClaims) cred.Credential {
	t.Helper()

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	token.Header["kid"] = kid
	signed, err := token.SignedString(key)
	if err != nil {
		t.Fatalf("SignedString(...) error = %v, want nil", err)
	}
	return cred.Credential(signed)
}

func TestClaimsFrom(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		subject auth.Subject
		want    jwt.MapClaims
		wantOK  bool
	}{
		{
			name:    "ClaimsPresent",
			subject: auth.Subject{Details: jwt.MapClaims{"sub": "user-1"}},
			want:    jwt.MapClaims{"sub": "user-1"},
			wantOK:  true,
		}, {
			name:    "NoDetails",
			subject: auth.Subject{ID: "user-1"},
			want:    nil,
			wantOK:  false,
		}, {
			name:    "OtherDetails",
			subject: auth.Subject{Details: "user-1"},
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
			claims, ok := jwtauth.ClaimsFrom(subject)

			// Assert
			if got, want := ok, tc.wantOK; !cmp.Equal(got, want) {
				t.Fatalf("ClaimsFrom(...) ok = %t, want %t", got, want)
			}
			if got, want := claims, tc.want; !cmp.Equal(got, want) {
				t.Errorf("ClaimsFrom(...) mismatch (-want +got):\n%s", cmp.Diff(want, got))
			}
		})
	}
}

func TestVerifier_Verify(t *testing.T) {
	t.Parallel()

	future := numericDate(time.Now().Add(time.Hour))
	past := numericDate(time.Now().Add(-time.Hour))
	testCases := []struct {
		name       string
		credential cred.Credential
		opts       []jwt.ParserOption
		want       auth.Subject
		wantErr    error
	}{
		{
			name: "SubjectAndScopes",
			credential: signToken(t, "primary", primaryKey, jwt.MapClaims{
				"sub":   "user-1",
				"scope": "read write",
				"exp":   future,
			}),
			opts: nil,
			want: auth.Subject{
				ID:     "user-1",
				Scopes: []string{"read", "write"},
				Details: jwt.MapClaims{
					"sub":   "user-1",
					"scope": "read write",
					"exp":   future,
				},
			},
			wantErr: nil,
		}, {
			name: "NoSubject",
			credential: signToken(t, "primary", primaryKey, jwt.MapClaims{
				"scope": "read",
				"exp":   future,
			}),
			opts: nil,
			want: auth.Subject{
				Scopes: []string{"read"},
				Details: jwt.MapClaims{
					"scope": "read",
					"exp":   future,
				},
			},
			wantErr: nil,
		}, {
			name: "SubjectNotString",
			credential: signToken(t, "primary", primaryKey, jwt.MapClaims{
				"sub": float64(123),
				"exp": future,
			}),
			opts: nil,
			want: auth.Subject{
				Details: jwt.MapClaims{
					"sub": float64(123),
					"exp": future,
				},
			},
			wantErr: nil,
		}, {
			name: "NoScopes",
			credential: signToken(t, "primary", primaryKey, jwt.MapClaims{
				"sub": "user-1",
				"exp": future,
			}),
			opts: nil,
			want: auth.Subject{
				ID: "user-1",
				Details: jwt.MapClaims{
					"sub": "user-1",
					"exp": future,
				},
			},
			wantErr: nil,
		}, {
			name: "ScopesFromSCP",
			credential: signToken(t, "primary", primaryKey, jwt.MapClaims{
				"sub": "user-1",
				"scp": []any{"read", "write"},
				"exp": future,
			}),
			opts: nil,
			want: auth.Subject{
				ID:     "user-1",
				Scopes: []string{"read", "write"},
				Details: jwt.MapClaims{
					"sub": "user-1",
					"scp": []any{"read", "write"},
					"exp": future,
				},
			},
			wantErr: nil,
		}, {
			name: "SCPContainsNonString",
			credential: signToken(t, "primary", primaryKey, jwt.MapClaims{
				"sub": "user-1",
				"scp": []any{"read", float64(1)},
				"exp": future,
			}),
			opts: nil,
			want: auth.Subject{
				ID:     "user-1",
				Scopes: []string{"read"},
				Details: jwt.MapClaims{
					"sub": "user-1",
					"scp": []any{"read", float64(1)},
					"exp": future,
				},
			},
			wantErr: nil,
		}, {
			name: "SCPNotArray",
			credential: signToken(t, "primary", primaryKey, jwt.MapClaims{
				"sub": "user-1",
				"scp": "read",
				"exp": future,
			}),
			opts: nil,
			want: auth.Subject{
				ID: "user-1",
				Details: jwt.MapClaims{
					"sub": "user-1",
					"scp": "read",
					"exp": future,
				},
			},
			wantErr: nil,
		}, {
			name: "ScopePreferredOverSCP",
			credential: signToken(t, "primary", primaryKey, jwt.MapClaims{
				"sub":   "user-1",
				"scope": "read",
				"scp":   []any{"write"},
				"exp":   future,
			}),
			opts: nil,
			want: auth.Subject{
				ID:     "user-1",
				Scopes: []string{"read"},
				Details: jwt.MapClaims{
					"sub":   "user-1",
					"scope": "read",
					"scp":   []any{"write"},
					"exp":   future,
				},
			},
			wantErr: nil,
		}, {
			name: "SecondaryKey",
			credential: signToken(t, "secondary", secondaryKey, jwt.MapClaims{
				"sub": "user-1",
				"exp": future,
			}),
			opts: nil,
			want: auth.Subject{
				ID: "user-1",
				Details: jwt.MapClaims{
					"sub": "user-1",
					"exp": future,
				},
			},
			wantErr: nil,
		}, {
			name: "IssuerMatches",
			credential: signToken(t, "primary", primaryKey, jwt.MapClaims{
				"sub": "user-1",
				"iss": "https://issuer.example",
				"exp": future,
			}),
			opts: []jwt.ParserOption{jwt.WithIssuer("https://issuer.example")},
			want: auth.Subject{
				ID: "user-1",
				Details: jwt.MapClaims{
					"sub": "user-1",
					"iss": "https://issuer.example",
					"exp": future,
				},
			},
			wantErr: nil,
		}, {
			name: "ExpiredWithinLeeway",
			credential: signToken(t, "primary", primaryKey, jwt.MapClaims{
				"sub": "user-1",
				"exp": past,
			}),
			opts: []jwt.ParserOption{jwt.WithLeeway(2 * time.Hour)},
			want: auth.Subject{
				ID: "user-1",
				Details: jwt.MapClaims{
					"sub": "user-1",
					"exp": past,
				},
			},
			wantErr: nil,
		}, {
			name: "NotExpiredAtParserTime",
			credential: signToken(t, "primary", primaryKey, jwt.MapClaims{
				"sub": "user-1",
				"exp": past,
			}),
			opts: []jwt.ParserOption{jwt.WithTimeFunc(func() time.Time {
				return time.Now().Add(-2 * time.Hour)
			})},
			want: auth.Subject{
				ID: "user-1",
				Details: jwt.MapClaims{
					"sub": "user-1",
					"exp": past,
				},
			},
			wantErr: nil,
		}, {
			name: "Expired",
			credential: signToken(t, "primary", primaryKey, jwt.MapClaims{
				"sub": "user-1",
				"exp": past,
			}),
			opts:    nil,
			want:    auth.Subject{},
			wantErr: &auth.AuthenticationError{Err: jwt.ErrTokenExpired},
		}, {
			name: "NoExpiry",
			credential: signToken(t, "primary", primaryKey, jwt.MapClaims{
				"sub": "user-1",
			}),
			opts:    nil,
			want:    auth.Subject{},
			wantErr: &auth.AuthenticationError{Err: jwt.ErrTokenRequiredClaimMissing},
		}, {
			name: "IssuerDoesNotMatch",
			credential: signToken(t, "primary", primaryKey, jwt.MapClaims{
				"sub": "user-1",
				"iss": "https://other.example",
				"exp": future,
			}),
			opts:    []jwt.ParserOption{jwt.WithIssuer("https://issuer.example")},
			want:    auth.Subject{},
			wantErr: &auth.AuthenticationError{Err: jwt.ErrTokenInvalidIssuer},
		}, {
			name: "AudienceDoesNotMatch",
			credential: signToken(t, "primary", primaryKey, jwt.MapClaims{
				"sub": "user-1",
				"aud": "other-api",
				"exp": future,
			}),
			opts:    []jwt.ParserOption{jwt.WithAudience("api")},
			want:    auth.Subject{},
			wantErr: &auth.AuthenticationError{Err: jwt.ErrTokenInvalidAudience},
		}, {
			name: "AlgorithmNotAllowed",
			credential: signToken(t, "primary", primaryKey, jwt.MapClaims{
				"sub": "user-1",
				"exp": future,
			}),
			opts:    []jwt.ParserOption{jwt.WithValidMethods([]string{"RS256"})},
			want:    auth.Subject{},
			wantErr: &auth.AuthenticationError{Err: jwt.ErrTokenSignatureInvalid},
		}, {
			name: "SignedByOtherKey",
			credential: signToken(t, "primary", secondaryKey, jwt.MapClaims{
				"sub": "user-1",
				"exp": future,
			}),
			opts:    nil,
			want:    auth.Subject{},
			wantErr: &auth.AuthenticationError{Err: jwt.ErrTokenSignatureInvalid},
		}, {
			name: "UnknownKeyID",
			credential: signToken(t, "tertiary", primaryKey, jwt.MapClaims{
				"sub": "user-1",
				"exp": future,
			}),
			opts:    nil,
			want:    auth.Subject{},
			wantErr: &auth.AuthenticationError{Err: jwtauth.ErrUnknownKey},
		}, {
			name:       "MalformedToken",
			credential: "not-a-token",
			opts:       nil,
			want:       auth.Subject{},
			wantErr:    &auth.AuthenticationError{Err: jwt.ErrTokenMalformed},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := jwtauth.NewVerifier(keySource(), tc.opts...)
			ctx := t.Context()

			// Act
			subject, err := sut.Verify(ctx, tc.credential)

			// Assert
			opts := cmp.Options{authtest.CompareAuthenticationErrors()}
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, opts) {
				t.Fatalf("Verifier.Verify(...) error = %v, want %v", got, want)
			}
			if got, want := subject, tc.want; !cmp.Equal(got, want) {
				t.Errorf("Verifier.Verify(...) mismatch (-want +got):\n%s", cmp.Diff(want, got))
			}
		})
	}
}

type accountClaims struct {
	jwt.RegisteredClaims

	Email string `json:"email"`
}

type mistypedClaims struct {
	jwt.RegisteredClaims `json:"-"`

	Email int `json:"email"`
}

func TestVerifier_VerifyInto(t *testing.T) {
	t.Parallel()

	expiry := time.Now().Add(time.Hour)
	testCases := []struct {
		name       string
		credential cred.Credential
		claims     jwt.Claims
		want       jwt.Claims
		wantErr    error
	}{
		{
			name: "ClaimsDecoded",
			credential: signToken(t, "primary", primaryKey, jwt.MapClaims{
				"sub":   "user-1",
				"email": "user@example.com",
				"exp":   numericDate(expiry),
			}),
			claims: &accountClaims{},
			want: &accountClaims{
				RegisteredClaims: jwt.RegisteredClaims{
					Subject:   "user-1",
					ExpiresAt: jwt.NewNumericDate(expiry),
				},
				Email: "user@example.com",
			},
			wantErr: nil,
		}, {
			name: "ClaimMissing",
			credential: signToken(t, "primary", primaryKey, jwt.MapClaims{
				"sub": "user-1",
				"exp": numericDate(expiry),
			}),
			claims: &accountClaims{},
			want: &accountClaims{
				RegisteredClaims: jwt.RegisteredClaims{
					Subject:   "user-1",
					ExpiresAt: jwt.NewNumericDate(expiry),
				},
			},
			wantErr: nil,
		}, {
			name: "SignedByOtherKey",
			credential: signToken(t, "primary", secondaryKey, jwt.MapClaims{
				"sub":   "user-1",
				"email": "user@example.com",
				"exp":   numericDate(expiry),
			}),
			claims:  &accountClaims{},
			want:    &accountClaims{},
			wantErr: &auth.AuthenticationError{Err: jwt.ErrTokenSignatureInvalid},
		}, {
			name: "ClaimTypeMismatch",
			credential: signToken(t, "primary", primaryKey, jwt.MapClaims{
				"sub":   "user-1",
				"email": "user@example.com",
				"exp":   numericDate(expiry),
			}),
			claims:  &mistypedClaims{},
			want:    &mistypedClaims{},
			wantErr: &auth.AuthenticationError{Err: jwt.ErrTokenMalformed},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := jwtauth.NewVerifier(keySource())
			claims := tc.claims
			ctx := t.Context()

			// Act
			err := sut.VerifyInto(ctx, tc.credential, claims)

			// Assert
			opts := cmp.Options{authtest.CompareAuthenticationErrors()}
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, opts) {
				t.Fatalf("Verifier.VerifyInto(...) error = %v, want %v", got, want)
			}
			if got, want := claims, tc.want; !cmp.Equal(got, want) {
				t.Errorf("Verifier.VerifyInto(...) mismatch (-want +got):\n%s", cmp.Diff(want, got))
			}
		})
	}
}
