package auth_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/bitwizeshift/go-http-middleware/httpclient/auth"
	"github.com/bitwizeshift/go-http-middleware/httpclient/auth/authtest"
	"github.com/bitwizeshift/go-http-middleware/httpclient/httpclienttest"
)

// compareHeaders returns a [cmp.Option] that compares two [http.Response]
// objects by their headers.
func compareHeaders() cmp.Option {
	return cmp.Transformer("Header", func(r http.Response) http.Header {
		return r.Header
	})
}

func TestBearerTokenSource(t *testing.T) {
	t.Parallel()

	testErr := errors.New("test error")

	testCases := []struct {
		name    string
		source  auth.TokenSource
		header  http.Header
		want    *http.Response
		wantErr error
	}{
		{
			name:   "HeaderAdded",
			source: auth.FixedToken("token"),
			header: http.Header{},
			want: &http.Response{
				Header: http.Header{
					"Authorization": {"Bearer token"},
				},
			},
			wantErr: nil,
		}, {
			name:   "HeaderReplaced",
			source: auth.FixedToken("token"),
			header: http.Header{
				"Authorization": {"other"},
			},
			want: &http.Response{
				Header: http.Header{
					"Authorization": {"Bearer token"},
				},
			},
			wantErr: nil,
		}, {
			name:   "OtherHeadersForwarded",
			source: auth.FixedToken("token"),
			header: http.Header{
				"X-Test": {"value"},
			},
			want: &http.Response{
				Header: http.Header{
					"Authorization": {"Bearer token"},
					"X-Test":        {"value"},
				},
			},
			wantErr: nil,
		}, {
			name:    "SourceFails",
			source:  authtest.ErrTokenSource(testErr),
			header:  http.Header{},
			want:    nil,
			wantErr: testErr,
		}, {
			name:    "EmptyToken",
			source:  auth.FixedToken(""),
			header:  http.Header{},
			want:    nil,
			wantErr: auth.ErrEmptyAuthToken,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			r := httptest.NewRequest(http.MethodPost, "/", nil)
			r.Header = tc.header
			transport := httpclienttest.EchoRoundTripper()
			middleware := auth.BearerTokenSource(tc.source)
			sut := middleware.Chain(transport)

			// Act
			resp, err := sut.RoundTrip(r)

			// Assert
			opts := compareHeaders()
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("BearerTokenSource(...).RoundTrip(...) error = %v, want %v", got, want)
			}
			if got, want := resp, tc.want; !cmp.Equal(got, want, opts) {
				t.Errorf("BearerTokenSource(...).RoundTrip(...) mismatch (-want +got):\n%s", cmp.Diff(want, got, opts))
			}
		})
	}
}

func TestAuthorizationSource(t *testing.T) {
	t.Parallel()

	testErr := errors.New("test error")

	testCases := []struct {
		name    string
		scheme  string
		source  auth.TokenSource
		header  http.Header
		want    *http.Response
		wantErr error
	}{
		{
			name:   "HeaderAdded",
			scheme: "Custom",
			source: auth.FixedToken("token"),
			header: http.Header{},
			want: &http.Response{
				Header: http.Header{
					"Authorization": {"Custom token"},
				},
			},
			wantErr: nil,
		}, {
			name:   "HeaderReplaced",
			scheme: "Custom",
			source: auth.FixedToken("token"),
			header: http.Header{
				"Authorization": {"other"},
			},
			want: &http.Response{
				Header: http.Header{
					"Authorization": {"Custom token"},
				},
			},
			wantErr: nil,
		}, {
			name:   "OtherHeadersForwarded",
			scheme: "Custom",
			source: auth.FixedToken("token"),
			header: http.Header{
				"X-Test": {"value"},
			},
			want: &http.Response{
				Header: http.Header{
					"Authorization": {"Custom token"},
					"X-Test":        {"value"},
				},
			},
			wantErr: nil,
		}, {
			name:    "SourceFails",
			scheme:  "Custom",
			source:  authtest.ErrTokenSource(testErr),
			header:  http.Header{},
			want:    nil,
			wantErr: testErr,
		}, {
			name:    "EmptyToken",
			scheme:  "Custom",
			source:  auth.FixedToken(""),
			header:  http.Header{},
			want:    nil,
			wantErr: auth.ErrEmptyAuthToken,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			r := httptest.NewRequest(http.MethodPost, "/", nil)
			r.Header = tc.header
			transport := httpclienttest.EchoRoundTripper()
			middleware := auth.AuthorizationSource(tc.scheme, tc.source)
			sut := middleware.Chain(transport)

			// Act
			resp, err := sut.RoundTrip(r)

			// Assert
			opts := compareHeaders()
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("AuthorizationSource(...).RoundTrip(...) error = %v, want %v", got, want)
			}
			if got, want := resp, tc.want; !cmp.Equal(got, want, opts) {
				t.Errorf("AuthorizationSource(...).RoundTrip(...) mismatch (-want +got):\n%s", cmp.Diff(want, got, opts))
			}
		})
	}
}

func TestAPIKeySource(t *testing.T) {
	t.Parallel()

	testErr := errors.New("test error")

	testCases := []struct {
		name    string
		key     string
		source  auth.TokenSource
		header  http.Header
		want    *http.Response
		wantErr error
	}{
		{
			name:   "HeaderAdded",
			key:    "X-Api-Key",
			source: auth.FixedToken("token"),
			header: http.Header{},
			want: &http.Response{
				Header: http.Header{
					"X-Api-Key": {"token"},
				},
			},
			wantErr: nil,
		}, {
			name:   "HeaderReplaced",
			key:    "X-Api-Key",
			source: auth.FixedToken("token"),
			header: http.Header{
				"X-Api-Key": {"other"},
			},
			want: &http.Response{
				Header: http.Header{
					"X-Api-Key": {"token"},
				},
			},
			wantErr: nil,
		}, {
			name:   "OtherHeadersForwarded",
			key:    "X-Api-Key",
			source: auth.FixedToken("token"),
			header: http.Header{
				"X-Test": {"value"},
			},
			want: &http.Response{
				Header: http.Header{
					"X-Api-Key": {"token"},
					"X-Test":    {"value"},
				},
			},
			wantErr: nil,
		}, {
			name:    "SourceFails",
			key:     "X-Api-Key",
			source:  authtest.ErrTokenSource(testErr),
			header:  http.Header{},
			want:    nil,
			wantErr: testErr,
		}, {
			name:    "EmptyToken",
			key:     "X-Api-Key",
			source:  auth.FixedToken(""),
			header:  http.Header{},
			want:    nil,
			wantErr: auth.ErrEmptyAuthToken,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			r := httptest.NewRequest(http.MethodPost, "/", nil)
			r.Header = tc.header
			transport := httpclienttest.EchoRoundTripper()
			middleware := auth.APIKeySource(tc.key, tc.source)
			sut := middleware.Chain(transport)

			// Act
			resp, err := sut.RoundTrip(r)

			// Assert
			opts := compareHeaders()
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("APIKeySource(...).RoundTrip(...) error = %v, want %v", got, want)
			}
			if got, want := resp, tc.want; !cmp.Equal(got, want, opts) {
				t.Errorf("APIKeySource(...).RoundTrip(...) mismatch (-want +got):\n%s", cmp.Diff(want, got, opts))
			}
		})
	}
}
