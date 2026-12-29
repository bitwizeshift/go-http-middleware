package auth_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/go-cmp/cmp"

	jwtauth "github.com/bitwizeshift/go-http-middleware/contrib/jwt/httpserver/auth"
	"github.com/bitwizeshift/go-http-middleware/httpserver/auth"
	"github.com/bitwizeshift/go-http-middleware/httpserver/auth/authtest"
)

func subjectWithClaims(claims jwt.MapClaims) auth.Subject {
	return auth.Subject{ID: "user-1", Details: claims}
}

func TestRequireAnyClaim(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		values  []string
		subject auth.Subject
		wantErr error
	}{
		{
			name:    "ClaimMatches",
			values:  []string{"admin", "editor"},
			subject: subjectWithClaims(jwt.MapClaims{"role": "editor"}),
			wantErr: nil,
		}, {
			name:    "ClaimDoesNotMatch",
			values:  []string{"admin", "editor"},
			subject: subjectWithClaims(jwt.MapClaims{"role": "viewer"}),
			wantErr: &auth.AuthorizationError{
				Requirement: "claim:role",
				Required:    []string{"admin", "editor"},
				Actual:      []string{"viewer"},
			},
		}, {
			name:    "ClaimMissing",
			values:  []string{"admin"},
			subject: subjectWithClaims(jwt.MapClaims{"other": "admin"}),
			wantErr: &auth.AuthorizationError{
				Requirement: "claim:role",
				Required:    []string{"admin"},
				Actual:      nil,
			},
		}, {
			name:    "ClaimNotString",
			values:  []string{"admin"},
			subject: subjectWithClaims(jwt.MapClaims{"role": []any{"admin"}}),
			wantErr: &auth.AuthorizationError{
				Requirement: "claim:role",
				Required:    []string{"admin"},
				Actual:      nil,
			},
		}, {
			name:    "NoClaims",
			values:  []string{"admin"},
			subject: auth.Subject{ID: "user-1"},
			wantErr: &auth.AuthorizationError{
				Requirement: "claim:role",
				Required:    []string{"admin"},
				Actual:      nil,
			},
		}, {
			name:    "NoValuesRequired",
			values:  nil,
			subject: subjectWithClaims(jwt.MapClaims{"role": "admin"}),
			wantErr: &auth.AuthorizationError{
				Requirement: "claim:role",
				Required:    nil,
				Actual:      []string{"admin"},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := jwtauth.RequireAnyClaim("role", tc.values...)
			r := httptest.NewRequest(http.MethodGet, "/", nil)

			// Act
			err := sut.Authorize(r, tc.subject)

			// Assert
			opts := cmp.Options{authtest.CompareAuthorizationErrors()}
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, opts) {
				t.Fatalf("RequireAnyClaim(...).Authorize(...) error mismatch (-want +got):\n%s", cmp.Diff(want, got, opts))
			}
		})
	}
}

func TestRequireAllClaims(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		values  []string
		subject auth.Subject
		wantErr error
	}{
		{
			name:    "AllValuesHeld",
			values:  []string{"dev", "ops"},
			subject: subjectWithClaims(jwt.MapClaims{"groups": []any{"ops", "dev", "qa"}}),
			wantErr: nil,
		}, {
			name:    "AllValuesHeldStringSlice",
			values:  []string{"dev", "ops"},
			subject: subjectWithClaims(jwt.MapClaims{"groups": []string{"dev", "ops"}}),
			wantErr: nil,
		}, {
			name:    "OneValueMissing",
			values:  []string{"dev", "ops"},
			subject: subjectWithClaims(jwt.MapClaims{"groups": []any{"dev"}}),
			wantErr: &auth.AuthorizationError{
				Requirement: "claim:groups",
				Required:    []string{"dev", "ops"},
				Actual:      []string{"dev"},
			},
		}, {
			name:    "ClaimMissing",
			values:  []string{"dev"},
			subject: subjectWithClaims(jwt.MapClaims{"other": []any{"dev"}}),
			wantErr: &auth.AuthorizationError{
				Requirement: "claim:groups",
				Required:    []string{"dev"},
				Actual:      nil,
			},
		}, {
			name:    "ClaimNotArray",
			values:  []string{"dev"},
			subject: subjectWithClaims(jwt.MapClaims{"groups": "dev"}),
			wantErr: &auth.AuthorizationError{
				Requirement: "claim:groups",
				Required:    []string{"dev"},
				Actual:      nil,
			},
		}, {
			name:    "ArrayContainsNonString",
			values:  []string{"dev"},
			subject: subjectWithClaims(jwt.MapClaims{"groups": []any{"dev", float64(1)}}),
			wantErr: &auth.AuthorizationError{
				Requirement: "claim:groups",
				Required:    []string{"dev"},
				Actual:      nil,
			},
		}, {
			name:    "NoClaims",
			values:  []string{"dev"},
			subject: auth.Subject{ID: "user-1"},
			wantErr: &auth.AuthorizationError{
				Requirement: "claim:groups",
				Required:    []string{"dev"},
				Actual:      nil,
			},
		}, {
			name:    "NoValuesRequired",
			values:  nil,
			subject: subjectWithClaims(jwt.MapClaims{"groups": []any{"dev"}}),
			wantErr: nil,
		}, {
			name:    "NoValuesRequiredNoClaims",
			values:  nil,
			subject: auth.Subject{ID: "user-1"},
			wantErr: nil,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := jwtauth.RequireAllClaims("groups", tc.values...)
			r := httptest.NewRequest(http.MethodGet, "/", nil)

			// Act
			err := sut.Authorize(r, tc.subject)

			// Assert
			opts := cmp.Options{authtest.CompareAuthorizationErrors()}
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, opts) {
				t.Fatalf("RequireAllClaims(...).Authorize(...) error mismatch (-want +got):\n%s", cmp.Diff(want, got, opts))
			}
		})
	}
}

func TestRequireIssuer(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		issuers []string
		subject auth.Subject
		wantErr error
	}{
		{
			name:    "IssuerMatches",
			issuers: []string{"https://a.example", "https://b.example"},
			subject: subjectWithClaims(jwt.MapClaims{"iss": "https://b.example"}),
			wantErr: nil,
		}, {
			name:    "IssuerDoesNotMatch",
			issuers: []string{"https://a.example"},
			subject: subjectWithClaims(jwt.MapClaims{"iss": "https://b.example"}),
			wantErr: &auth.AuthorizationError{
				Requirement: "claim:iss",
				Required:    []string{"https://a.example"},
				Actual:      []string{"https://b.example"},
			},
		}, {
			name:    "IssuerMissing",
			issuers: []string{"https://a.example"},
			subject: subjectWithClaims(jwt.MapClaims{"sub": "user-1"}),
			wantErr: &auth.AuthorizationError{
				Requirement: "claim:iss",
				Required:    []string{"https://a.example"},
				Actual:      nil,
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := jwtauth.RequireIssuer(tc.issuers...)
			r := httptest.NewRequest(http.MethodGet, "/", nil)

			// Act
			err := sut.Authorize(r, tc.subject)

			// Assert
			opts := cmp.Options{authtest.CompareAuthorizationErrors()}
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, opts) {
				t.Fatalf("RequireIssuer(...).Authorize(...) error mismatch (-want +got):\n%s", cmp.Diff(want, got, opts))
			}
		})
	}
}

func TestRequireAudience(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		audiences []string
		subject   auth.Subject
		wantErr   error
	}{
		{
			name:      "OneAudienceMatches",
			audiences: []string{"api", "web"},
			subject:   subjectWithClaims(jwt.MapClaims{"aud": "web"}),
			wantErr:   nil,
		}, {
			name:      "AudienceInListMatches",
			audiences: []string{"api"},
			subject:   subjectWithClaims(jwt.MapClaims{"aud": []any{"web", "api"}}),
			wantErr:   nil,
		}, {
			name:      "AudienceDoesNotMatch",
			audiences: []string{"api"},
			subject:   subjectWithClaims(jwt.MapClaims{"aud": []any{"web", "cli"}}),
			wantErr: &auth.AuthorizationError{
				Requirement: "audience",
				Required:    []string{"api"},
				Actual:      []string{"web", "cli"},
			},
		}, {
			name:      "AudienceMissing",
			audiences: []string{"api"},
			subject:   subjectWithClaims(jwt.MapClaims{"sub": "user-1"}),
			wantErr: &auth.AuthorizationError{
				Requirement: "audience",
				Required:    []string{"api"},
				Actual:      nil,
			},
		}, {
			name:      "AudienceMalformed",
			audiences: []string{"api"},
			subject:   subjectWithClaims(jwt.MapClaims{"aud": float64(1)}),
			wantErr: &auth.AuthorizationError{
				Requirement: "audience",
				Required:    []string{"api"},
				Actual:      nil,
			},
		}, {
			name:      "EmptyAudienceRequired",
			audiences: []string{""},
			subject:   subjectWithClaims(jwt.MapClaims{"aud": ""}),
			wantErr: &auth.AuthorizationError{
				Requirement: "audience",
				Required:    []string{""},
				Actual:      []string{""},
			},
		}, {
			name:      "NoClaims",
			audiences: []string{"api"},
			subject:   auth.Subject{ID: "user-1"},
			wantErr: &auth.AuthorizationError{
				Requirement: "audience",
				Required:    []string{"api"},
				Actual:      nil,
			},
		}, {
			name:      "NoAudiencesRequired",
			audiences: nil,
			subject:   subjectWithClaims(jwt.MapClaims{"aud": "api"}),
			wantErr: &auth.AuthorizationError{
				Requirement: "audience",
				Required:    nil,
				Actual:      []string{"api"},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := jwtauth.RequireAudience(tc.audiences...)
			r := httptest.NewRequest(http.MethodGet, "/", nil)

			// Act
			err := sut.Authorize(r, tc.subject)

			// Assert
			opts := cmp.Options{authtest.CompareAuthorizationErrors()}
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, opts) {
				t.Fatalf("RequireAudience(...).Authorize(...) error mismatch (-want +got):\n%s", cmp.Diff(want, got, opts))
			}
		})
	}
}

func TestRequireBoolClaim(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		value   bool
		subject auth.Subject
		wantErr error
	}{
		{
			name:    "TrueMatches",
			value:   true,
			subject: subjectWithClaims(jwt.MapClaims{"email_verified": true}),
			wantErr: nil,
		}, {
			name:    "FalseMatches",
			value:   false,
			subject: subjectWithClaims(jwt.MapClaims{"email_verified": false}),
			wantErr: nil,
		}, {
			name:    "ClaimDoesNotMatch",
			value:   true,
			subject: subjectWithClaims(jwt.MapClaims{"email_verified": false}),
			wantErr: &auth.AuthorizationError{
				Requirement: "claim:email_verified",
				Required:    []string{"true"},
				Actual:      []string{"false"},
			},
		}, {
			name:    "ClaimMissing",
			value:   false,
			subject: subjectWithClaims(jwt.MapClaims{"sub": "user-1"}),
			wantErr: &auth.AuthorizationError{
				Requirement: "claim:email_verified",
				Required:    []string{"false"},
				Actual:      nil,
			},
		}, {
			name:    "ClaimNotBool",
			value:   true,
			subject: subjectWithClaims(jwt.MapClaims{"email_verified": "true"}),
			wantErr: &auth.AuthorizationError{
				Requirement: "claim:email_verified",
				Required:    []string{"true"},
				Actual:      nil,
			},
		}, {
			name:    "NoClaims",
			value:   false,
			subject: auth.Subject{ID: "user-1"},
			wantErr: &auth.AuthorizationError{
				Requirement: "claim:email_verified",
				Required:    []string{"false"},
				Actual:      nil,
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := jwtauth.RequireBoolClaim("email_verified", tc.value)
			r := httptest.NewRequest(http.MethodGet, "/", nil)

			// Act
			err := sut.Authorize(r, tc.subject)

			// Assert
			opts := cmp.Options{authtest.CompareAuthorizationErrors()}
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, opts) {
				t.Fatalf("RequireBoolClaim(...).Authorize(...) error mismatch (-want +got):\n%s", cmp.Diff(want, got, opts))
			}
		})
	}
}

// issuedAt returns the "iat" claim of a token that has the given age at the
// time when a [synctest] bubble starts.
func issuedAt(age time.Duration) float64 {
	bubbleStart := time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC)
	return float64(bubbleStart.Add(-age).Unix())
}

func TestRequireMaxTokenAge(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		maxAge  time.Duration
		subject auth.Subject
		wantErr error
	}{
		{
			name:    "YoungerThanMaxAge",
			maxAge:  time.Hour,
			subject: subjectWithClaims(jwt.MapClaims{"iat": issuedAt(30 * time.Minute)}),
			wantErr: nil,
		}, {
			name:    "EqualToMaxAge",
			maxAge:  time.Hour,
			subject: subjectWithClaims(jwt.MapClaims{"iat": issuedAt(time.Hour)}),
			wantErr: nil,
		}, {
			name:    "OlderThanMaxAge",
			maxAge:  time.Hour,
			subject: subjectWithClaims(jwt.MapClaims{"iat": issuedAt(2 * time.Hour)}),
			wantErr: &auth.AuthorizationError{
				Requirement: "token-age",
				Required:    []string{"1h0m0s"},
				Actual:      []string{"2h0m0s"},
			},
		}, {
			name:    "IssuedInFuture",
			maxAge:  time.Hour,
			subject: subjectWithClaims(jwt.MapClaims{"iat": issuedAt(-time.Minute)}),
			wantErr: &auth.AuthorizationError{
				Requirement: "token-age",
				Required:    []string{"1h0m0s"},
				Actual:      []string{"-1m0s"},
			},
		}, {
			name:    "IssuedAtMissing",
			maxAge:  time.Hour,
			subject: subjectWithClaims(jwt.MapClaims{"sub": "user-1"}),
			wantErr: &auth.AuthorizationError{
				Requirement: "token-age",
				Required:    []string{"1h0m0s"},
				Actual:      nil,
			},
		}, {
			name:    "IssuedAtMalformed",
			maxAge:  time.Hour,
			subject: subjectWithClaims(jwt.MapClaims{"iat": "yesterday"}),
			wantErr: &auth.AuthorizationError{
				Requirement: "token-age",
				Required:    []string{"1h0m0s"},
				Actual:      nil,
			},
		}, {
			name:    "NoClaims",
			maxAge:  time.Hour,
			subject: auth.Subject{ID: "user-1"},
			wantErr: &auth.AuthorizationError{
				Requirement: "token-age",
				Required:    []string{"1h0m0s"},
				Actual:      nil,
			},
		}, {
			name:    "ZeroMaxAge",
			maxAge:  0,
			subject: subjectWithClaims(jwt.MapClaims{"iat": issuedAt(0)}),
			wantErr: &auth.AuthorizationError{
				Requirement: "token-age",
				Required:    []string{"0s"},
				Actual:      []string{"0s"},
			},
		}, {
			name:    "NegativeMaxAge",
			maxAge:  -time.Hour,
			subject: subjectWithClaims(jwt.MapClaims{"iat": issuedAt(0)}),
			wantErr: &auth.AuthorizationError{
				Requirement: "token-age",
				Required:    []string{"-1h0m0s"},
				Actual:      []string{"0s"},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				// Arrange
				sut := jwtauth.RequireMaxTokenAge(tc.maxAge)
				r := httptest.NewRequest(http.MethodGet, "/", nil)

				// Act
				err := sut.Authorize(r, tc.subject)

				// Assert
				opts := cmp.Options{authtest.CompareAuthorizationErrors()}
				if got, want := err, tc.wantErr; !cmp.Equal(got, want, opts) {
					t.Fatalf("RequireMaxTokenAge(...).Authorize(...) error mismatch (-want +got):\n%s", cmp.Diff(want, got, opts))
				}
			})
		})
	}
}
