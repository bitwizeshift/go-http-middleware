package auth_test

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	oauth2auth "github.com/bitwizeshift/go-http-middleware/contrib/oauth2/httpserver/auth"
	oauth2authtest "github.com/bitwizeshift/go-http-middleware/contrib/oauth2/httpserver/auth/authtest"
	"github.com/bitwizeshift/go-http-middleware/httpserver/auth"
	"github.com/bitwizeshift/go-http-middleware/httpserver/auth/authtest"
)

func TestIntrospectionVerifier_Verify(t *testing.T) {
	t.Parallel()

	// A synctest bubble starts at this time.
	now := time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC).Unix()
	testCases := []struct {
		name         string
		introspector oauth2auth.Introspector
		audience     string
		issuer       string
		want         auth.Subject
		wantErr      error
	}{
		{
			name: "SubjectAndScopes",
			introspector: oauth2authtest.Introspector(oauth2auth.TokenInfo{
				Active:  true,
				Subject: "user-1",
				Scope:   "read write",
			}),
			audience: "",
			issuer:   "",
			want: auth.Subject{
				ID:     "user-1",
				Scopes: []string{"read", "write"},
				Details: oauth2auth.TokenInfo{
					Active:  true,
					Subject: "user-1",
					Scope:   "read write",
				},
			},
			wantErr: nil,
		}, {
			name:         "CredentialForwarded",
			introspector: oauth2auth.IntrospectorFunc(tokenAsSubject),
			audience:     "",
			issuer:       "",
			want: auth.Subject{
				ID:      "token",
				Details: oauth2auth.TokenInfo{Active: true, Subject: "token"},
			},
			wantErr: nil,
		}, {
			name: "AnyIssuerAndAudience",
			introspector: oauth2authtest.Introspector(oauth2auth.TokenInfo{
				Active:   true,
				Issuer:   "https://issuer.example",
				Audience: []string{"api"},
			}),
			audience: "",
			issuer:   "",
			want: auth.Subject{
				Details: oauth2auth.TokenInfo{
					Active:   true,
					Issuer:   "https://issuer.example",
					Audience: []string{"api"},
				},
			},
			wantErr: nil,
		}, {
			name: "IssuerMatches",
			introspector: oauth2authtest.Introspector(oauth2auth.TokenInfo{
				Active: true,
				Issuer: "https://issuer.example",
			}),
			audience: "",
			issuer:   "https://issuer.example",
			want: auth.Subject{
				Details: oauth2auth.TokenInfo{
					Active: true,
					Issuer: "https://issuer.example",
				},
			},
			wantErr: nil,
		}, {
			name: "AudienceListed",
			introspector: oauth2authtest.Introspector(oauth2auth.TokenInfo{
				Active:   true,
				Audience: []string{"admin", "api"},
			}),
			audience: "api",
			issuer:   "",
			want: auth.Subject{
				Details: oauth2auth.TokenInfo{
					Active:   true,
					Audience: []string{"admin", "api"},
				},
			},
			wantErr: nil,
		}, {
			name: "ExpiresInOneSecond",
			introspector: oauth2authtest.Introspector(oauth2auth.TokenInfo{
				Active:  true,
				Expires: now + 1,
			}),
			audience: "",
			issuer:   "",
			want: auth.Subject{
				Details: oauth2auth.TokenInfo{Active: true, Expires: now + 1},
			},
			wantErr: nil,
		}, {
			name:         "Inactive",
			introspector: oauth2authtest.Introspector(oauth2auth.TokenInfo{Active: false}),
			audience:     "",
			issuer:       "",
			want:         auth.Subject{},
			wantErr:      &auth.AuthenticationError{Err: oauth2auth.ErrInactive},
		}, {
			name: "IssuerDoesNotMatch",
			introspector: oauth2authtest.Introspector(oauth2auth.TokenInfo{
				Active: true,
				Issuer: "https://other.example",
			}),
			audience: "",
			issuer:   "https://issuer.example",
			want:     auth.Subject{},
			wantErr:  &auth.AuthenticationError{Err: oauth2auth.ErrIssuer},
		}, {
			name:         "NoIssuer",
			introspector: oauth2authtest.Introspector(oauth2auth.TokenInfo{Active: true}),
			audience:     "",
			issuer:       "https://issuer.example",
			want:         auth.Subject{},
			wantErr:      &auth.AuthenticationError{Err: oauth2auth.ErrIssuer},
		}, {
			name: "AudienceNotListed",
			introspector: oauth2authtest.Introspector(oauth2auth.TokenInfo{
				Active:   true,
				Audience: []string{"admin"},
			}),
			audience: "api",
			issuer:   "",
			want:     auth.Subject{},
			wantErr:  &auth.AuthenticationError{Err: oauth2auth.ErrAudience},
		}, {
			name:         "NoAudience",
			introspector: oauth2authtest.Introspector(oauth2auth.TokenInfo{Active: true}),
			audience:     "api",
			issuer:       "",
			want:         auth.Subject{},
			wantErr:      &auth.AuthenticationError{Err: oauth2auth.ErrAudience},
		}, {
			name: "ExpiresNow",
			introspector: oauth2authtest.Introspector(oauth2auth.TokenInfo{
				Active:  true,
				Expires: now,
			}),
			audience: "",
			issuer:   "",
			want:     auth.Subject{},
			wantErr:  &auth.AuthenticationError{Err: oauth2auth.ErrExpired},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				// Arrange
				sut := &oauth2auth.IntrospectionVerifier{
					Introspector: tc.introspector,
					Audience:     tc.audience,
					Issuer:       tc.issuer,
				}
				ctx := t.Context()

				// Act
				subject, err := sut.Verify(ctx, "token")

				// Assert
				if got, want := err, tc.wantErr; !cmp.Equal(got, want, authtest.CompareAuthenticationErrors()) {
					t.Fatalf("IntrospectionVerifier.Verify(...) error = %v, want %v", got, want)
				}
				opts := cmp.Options{cmpopts.EquateEmpty()}
				if got, want := subject, tc.want; !cmp.Equal(got, want, opts) {
					t.Errorf("IntrospectionVerifier.Verify(...) mismatch (-want +got):\n%s", cmp.Diff(want, got, opts))
				}
			})
		})
	}
}

func TestIntrospectionVerifier_Verify_IntrospectionFails_ReturnsIntrospectorError(t *testing.T) {
	t.Parallel()

	// Arrange
	testErr := errors.New("test error")
	sut := &oauth2auth.IntrospectionVerifier{
		Introspector: oauth2authtest.ErrIntrospector(testErr),
	}
	ctx := t.Context()
	wantSubject := auth.Subject{}

	// Act
	subject, err := sut.Verify(ctx, "token")

	// Assert
	if got, want := err, testErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("IntrospectionVerifier.Verify(...) error = %v, want %v", got, want)
	}
	if got, want := subject, wantSubject; !cmp.Equal(got, want) {
		t.Errorf("IntrospectionVerifier.Verify(...) mismatch (-want +got):\n%s", cmp.Diff(want, got))
	}
}
