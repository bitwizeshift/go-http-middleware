package auth_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	gcpauth "github.com/bitwizeshift/go-http-middleware/contrib/gcp/httpclient/auth"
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

func TestServerlessAuthorization(t *testing.T) {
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
					"X-Serverless-Authorization": {"Bearer token"},
				},
			},
			wantErr: nil,
		}, {
			name:   "ApplicationCredentialsForwarded",
			source: auth.FixedToken("token"),
			header: http.Header{
				"Authorization": {"Bearer user-token"},
			},
			want: &http.Response{
				Header: http.Header{
					"Authorization":              {"Bearer user-token"},
					"X-Serverless-Authorization": {"Bearer token"},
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
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.Header = tc.header
			transport := httpclienttest.EchoRoundTripper()
			middleware := gcpauth.ServerlessAuthorization(tc.source)
			sut := middleware.Chain(transport)

			// Act
			resp, err := sut.RoundTrip(r)

			// Assert
			opts := compareHeaders()
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("ServerlessAuthorization(...).RoundTrip(...) error = %v, want %v", got, want)
			}
			if got, want := resp, tc.want; !cmp.Equal(got, want, opts) {
				t.Errorf("ServerlessAuthorization(...).RoundTrip(...) mismatch (-want +got):\n%s", cmp.Diff(want, got, opts))
			}
		})
	}
}

func TestProxyAuthorization(t *testing.T) {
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
					"Proxy-Authorization": {"Bearer token"},
				},
			},
			wantErr: nil,
		}, {
			name:   "ApplicationCredentialsForwarded",
			source: auth.FixedToken("token"),
			header: http.Header{
				"Authorization": {"Bearer user-token"},
			},
			want: &http.Response{
				Header: http.Header{
					"Authorization":       {"Bearer user-token"},
					"Proxy-Authorization": {"Bearer token"},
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
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.Header = tc.header
			transport := httpclienttest.EchoRoundTripper()
			middleware := gcpauth.ProxyAuthorization(tc.source)
			sut := middleware.Chain(transport)

			// Act
			resp, err := sut.RoundTrip(r)

			// Assert
			opts := compareHeaders()
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("ProxyAuthorization(...).RoundTrip(...) error = %v, want %v", got, want)
			}
			if got, want := resp, tc.want; !cmp.Equal(got, want, opts) {
				t.Errorf("ProxyAuthorization(...).RoundTrip(...) mismatch (-want +got):\n%s", cmp.Diff(want, got, opts))
			}
		})
	}
}
