package auth_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/bitwizeshift/go-http-middleware/httpserver/auth"
	"github.com/bitwizeshift/go-http-middleware/httpserver/auth/authtest"
)

func TestAuthorizerFunc_Authorize(t *testing.T) {
	t.Parallel()

	// Arrange
	sut := auth.AuthorizerFunc(func(r *http.Request, subject auth.Subject) error {
		return &auth.AuthorizationError{
			Requirement: "method",
			Required:    []string{r.Method},
			Actual:      subject.Scopes,
		}
	})
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	subject := auth.Subject{ID: "user-1", Scopes: []string{"read"}}
	wantErr := &auth.AuthorizationError{
		Requirement: "method",
		Required:    []string{http.MethodGet},
		Actual:      []string{"read"},
	}

	// Act
	err := sut.Authorize(r, subject)

	// Assert
	opts := cmp.Options{authtest.CompareAuthorizationErrors()}
	if got, want := err, wantErr; !cmp.Equal(got, want, opts) {
		t.Fatalf("AuthorizerFunc.Authorize(...) error mismatch (-want +got):\n%s", cmp.Diff(want, got, opts))
	}
}

func TestRequireScopes(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		scopes  []string
		subject auth.Subject
		wantErr error
	}{
		{
			name:    "AllScopesHeld",
			scopes:  []string{"read", "write"},
			subject: auth.Subject{ID: "user-1", Scopes: []string{"read", "write", "admin"}},
			wantErr: nil,
		}, {
			name:    "OneScopeMissing",
			scopes:  []string{"read", "write"},
			subject: auth.Subject{ID: "user-1", Scopes: []string{"read"}},
			wantErr: &auth.AuthorizationError{
				Requirement: "scope",
				Required:    []string{"read", "write"},
				Actual:      []string{"read"},
			},
		}, {
			name:    "NoScopesHeld",
			scopes:  []string{"read"},
			subject: auth.Subject{ID: "user-1"},
			wantErr: &auth.AuthorizationError{
				Requirement: "scope",
				Required:    []string{"read"},
				Actual:      nil,
			},
		}, {
			name:    "NoScopesRequired",
			scopes:  nil,
			subject: auth.Subject{ID: "user-1"},
			wantErr: nil,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := auth.RequireScopes(tc.scopes...)
			r := httptest.NewRequest(http.MethodGet, "/", nil)

			// Act
			err := sut.Authorize(r, tc.subject)

			// Assert
			opts := cmp.Options{authtest.CompareAuthorizationErrors()}
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, opts) {
				t.Fatalf("RequireScopes(...).Authorize(...) error mismatch (-want +got):\n%s", cmp.Diff(want, got, opts))
			}
		})
	}
}

func TestRequireSubjects(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		ids     []string
		subject auth.Subject
		wantErr error
	}{
		{
			name:    "SubjectNamed",
			ids:     []string{"user-1", "user-2"},
			subject: auth.Subject{ID: "user-2"},
			wantErr: nil,
		}, {
			name:    "SubjectNotNamed",
			ids:     []string{"user-1"},
			subject: auth.Subject{ID: "user-3"},
			wantErr: &auth.AuthorizationError{
				Requirement: "subject",
				Required:    []string{"user-1"},
				Actual:      []string{"user-3"},
			},
		}, {
			name:    "SubjectWithoutID",
			ids:     []string{"user-1"},
			subject: auth.Subject{Scopes: []string{"read"}},
			wantErr: &auth.AuthorizationError{
				Requirement: "subject",
				Required:    []string{"user-1"},
				Actual:      nil,
			},
		}, {
			name:    "EmptyIDRequired",
			ids:     []string{""},
			subject: auth.Subject{},
			wantErr: &auth.AuthorizationError{
				Requirement: "subject",
				Required:    []string{""},
				Actual:      nil,
			},
		}, {
			name:    "NoSubjectsRequired",
			ids:     nil,
			subject: auth.Subject{ID: "user-1"},
			wantErr: &auth.AuthorizationError{
				Requirement: "subject",
				Required:    nil,
				Actual:      []string{"user-1"},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := auth.RequireSubjects(tc.ids...)
			r := httptest.NewRequest(http.MethodGet, "/", nil)

			// Act
			err := sut.Authorize(r, tc.subject)

			// Assert
			opts := cmp.Options{authtest.CompareAuthorizationErrors()}
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, opts) {
				t.Fatalf("RequireSubjects(...).Authorize(...) error mismatch (-want +got):\n%s", cmp.Diff(want, got, opts))
			}
		})
	}
}

func TestRequireAll(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		authorizers []auth.Authorizer
		subject     auth.Subject
		wantErr     error
	}{
		{
			name: "AllAdmit",
			authorizers: []auth.Authorizer{
				auth.RequireScopes("read"),
				auth.RequireSubjects("user-1"),
			},
			subject: auth.Subject{ID: "user-1", Scopes: []string{"read"}},
			wantErr: nil,
		}, {
			name: "OneRefuses",
			authorizers: []auth.Authorizer{
				auth.RequireScopes("read"),
				auth.RequireSubjects("user-2"),
			},
			subject: auth.Subject{ID: "user-1", Scopes: []string{"read"}},
			wantErr: &auth.AuthorizationError{
				Requirement: "subject",
				Required:    []string{"user-2"},
				Actual:      []string{"user-1"},
			},
		}, {
			name: "AllRefuse",
			authorizers: []auth.Authorizer{
				auth.RequireScopes("admin"),
				auth.RequireSubjects("user-2"),
			},
			subject: auth.Subject{ID: "user-1", Scopes: []string{"read"}},
			wantErr: &auth.AuthorizationError{
				Requirement: "scope",
				Required:    []string{"admin"},
				Actual:      []string{"read"},
			},
		}, {
			name:        "NoAuthorizers",
			authorizers: nil,
			subject:     auth.Subject{ID: "user-1"},
			wantErr:     nil,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := auth.RequireAll(tc.authorizers...)
			r := httptest.NewRequest(http.MethodGet, "/", nil)

			// Act
			err := sut.Authorize(r, tc.subject)

			// Assert
			opts := cmp.Options{authtest.CompareAuthorizationErrors()}
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, opts) {
				t.Fatalf("RequireAll(...).Authorize(...) error mismatch (-want +got):\n%s", cmp.Diff(want, got, opts))
			}
		})
	}
}

func TestRequireAny(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		authorizers []auth.Authorizer
		subject     auth.Subject
		wantErr     error
	}{
		{
			name: "AllAdmit",
			authorizers: []auth.Authorizer{
				auth.RequireScopes("read"),
				auth.RequireSubjects("user-1"),
			},
			subject: auth.Subject{ID: "user-1", Scopes: []string{"read"}},
			wantErr: nil,
		}, {
			name: "OneAdmits",
			authorizers: []auth.Authorizer{
				auth.RequireScopes("admin"),
				auth.RequireSubjects("user-1"),
			},
			subject: auth.Subject{ID: "user-1", Scopes: []string{"read"}},
			wantErr: nil,
		}, {
			name: "AllRefuse",
			authorizers: []auth.Authorizer{
				auth.RequireScopes("admin"),
				auth.RequireSubjects("user-2"),
			},
			subject: auth.Subject{ID: "user-1", Scopes: []string{"read"}},
			wantErr: &auth.AuthorizationError{
				Requirement: "subject",
				Required:    []string{"user-2"},
				Actual:      []string{"user-1"},
			},
		}, {
			name:        "NoAuthorizers",
			authorizers: nil,
			subject:     auth.Subject{ID: "user-1"},
			wantErr: &auth.AuthorizationError{
				Requirement: "any",
				Required:    nil,
				Actual:      nil,
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := auth.RequireAny(tc.authorizers...)
			r := httptest.NewRequest(http.MethodGet, "/", nil)

			// Act
			err := sut.Authorize(r, tc.subject)

			// Assert
			opts := cmp.Options{authtest.CompareAuthorizationErrors()}
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, opts) {
				t.Fatalf("RequireAny(...).Authorize(...) error mismatch (-want +got):\n%s", cmp.Diff(want, got, opts))
			}
		})
	}
}
