package auth_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-cmp/cmp"

	gcpauth "github.com/bitwizeshift/go-http-middleware/contrib/gcp/httpserver/auth"
	"github.com/bitwizeshift/go-http-middleware/httpserver/auth"
	"github.com/bitwizeshift/go-http-middleware/httpserver/auth/authtest"
)

func subjectWithClaims(claims gcpauth.IAPClaims) auth.Subject {
	return auth.Subject{ID: "user-1", Details: claims}
}

func TestRequireHostedDomain(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		domains []string
		subject auth.Subject
		wantErr error
	}{
		{
			name:    "DomainMatches",
			domains: []string{"a.example", "b.example"},
			subject: subjectWithClaims(gcpauth.IAPClaims{HostedDomain: "b.example"}),
			wantErr: nil,
		}, {
			name:    "DomainDoesNotMatch",
			domains: []string{"a.example"},
			subject: subjectWithClaims(gcpauth.IAPClaims{HostedDomain: "b.example"}),
			wantErr: &auth.AuthorizationError{
				Requirement: "hosted-domain",
				Required:    []string{"a.example"},
				Actual:      []string{"b.example"},
			},
		}, {
			name:    "NoDomain",
			domains: []string{"a.example"},
			subject: subjectWithClaims(gcpauth.IAPClaims{}),
			wantErr: &auth.AuthorizationError{
				Requirement: "hosted-domain",
				Required:    []string{"a.example"},
				Actual:      nil,
			},
		}, {
			name:    "NoClaims",
			domains: []string{"a.example"},
			subject: auth.Subject{ID: "user-1"},
			wantErr: &auth.AuthorizationError{
				Requirement: "hosted-domain",
				Required:    []string{"a.example"},
				Actual:      nil,
			},
		}, {
			name:    "EmptyDomainRequired",
			domains: []string{""},
			subject: subjectWithClaims(gcpauth.IAPClaims{}),
			wantErr: &auth.AuthorizationError{
				Requirement: "hosted-domain",
				Required:    []string{""},
				Actual:      nil,
			},
		}, {
			name:    "NoDomainsRequired",
			domains: nil,
			subject: subjectWithClaims(gcpauth.IAPClaims{HostedDomain: "a.example"}),
			wantErr: &auth.AuthorizationError{
				Requirement: "hosted-domain",
				Required:    nil,
				Actual:      []string{"a.example"},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := gcpauth.RequireHostedDomain(tc.domains...)
			r := httptest.NewRequest(http.MethodGet, "/", nil)

			// Act
			err := sut.Authorize(r, tc.subject)

			// Assert
			opts := cmp.Options{authtest.CompareAuthorizationErrors()}
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, opts) {
				t.Fatalf("RequireHostedDomain(...).Authorize(...) error mismatch (-want +got):\n%s", cmp.Diff(want, got, opts))
			}
		})
	}
}

func TestRequireAccessLevel(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		level   string
		subject auth.Subject
		wantErr error
	}{
		{
			name:  "LevelHeld",
			level: "level-2",
			subject: subjectWithClaims(gcpauth.IAPClaims{
				AccessLevels: []string{"level-1", "level-2"},
			}),
			wantErr: nil,
		}, {
			name:  "LevelNotHeld",
			level: "level-2",
			subject: subjectWithClaims(gcpauth.IAPClaims{
				AccessLevels: []string{"level-1"},
			}),
			wantErr: &auth.AuthorizationError{
				Requirement: "access-level",
				Required:    []string{"level-2"},
				Actual:      []string{"level-1"},
			},
		}, {
			name:    "NoClaims",
			level:   "level-1",
			subject: auth.Subject{ID: "user-1"},
			wantErr: &auth.AuthorizationError{
				Requirement: "access-level",
				Required:    []string{"level-1"},
				Actual:      nil,
			},
		}, {
			name:  "EmptyLevelRequired",
			level: "",
			subject: subjectWithClaims(gcpauth.IAPClaims{
				AccessLevels: []string{""},
			}),
			wantErr: &auth.AuthorizationError{
				Requirement: "access-level",
				Required:    []string{""},
				Actual:      []string{""},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := gcpauth.RequireAccessLevel(tc.level)
			r := httptest.NewRequest(http.MethodGet, "/", nil)

			// Act
			err := sut.Authorize(r, tc.subject)

			// Assert
			opts := cmp.Options{authtest.CompareAuthorizationErrors()}
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, opts) {
				t.Fatalf("RequireAccessLevel(...).Authorize(...) error mismatch (-want +got):\n%s", cmp.Diff(want, got, opts))
			}
		})
	}
}
