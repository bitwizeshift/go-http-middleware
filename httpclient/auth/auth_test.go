package auth_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/bitwizeshift/go-http-middleware/httpclient/auth"
	"github.com/bitwizeshift/go-http-middleware/httpclient/httpclienttest"
)

func TestBasicAuth(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		username string
		password string
		header   http.Header
		want     http.Header
	}{
		{
			name:     "HeaderAdded",
			username: "user",
			password: "pass",
			header:   http.Header{},
			want: http.Header{
				"Authorization": {"Basic dXNlcjpwYXNz"},
			},
		}, {
			name:     "HeaderReplaced",
			username: "user",
			password: "pass",
			header: http.Header{
				"Authorization": {"other"},
			},
			want: http.Header{
				"Authorization": {"Basic dXNlcjpwYXNz"},
			},
		}, {
			name:     "OtherHeadersForwarded",
			username: "user",
			password: "pass",
			header: http.Header{
				"X-Test": {"value"},
			},
			want: http.Header{
				"Authorization": {"Basic dXNlcjpwYXNz"},
				"X-Test":        {"value"},
			},
		}, {
			name:     "EmptyPassword",
			username: "user",
			password: "",
			header:   http.Header{},
			want: http.Header{
				"Authorization": {"Basic dXNlcjo="},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			r := httptest.NewRequest(http.MethodPost, "/", nil)
			r.Header = tc.header
			transport := httpclienttest.EchoRoundTripper()
			middleware := auth.BasicAuth(tc.username, tc.password)
			sut := middleware.Chain(transport)

			// Act
			resp, err := sut.RoundTrip(r)

			// Assert
			if got, want := err, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("BasicAuth(...).RoundTrip(...) error = %v, want %v", got, want)
			}
			if got, want := resp.Header, tc.want; !cmp.Equal(got, want) {
				t.Errorf("BasicAuth(...).RoundTrip(...) sent header mismatch (-want +got):\n%s", cmp.Diff(want, got))
			}
		})
	}
}

func TestBearerToken(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		token  string
		header http.Header
		want   http.Header
	}{
		{
			name:   "HeaderAdded",
			token:  "token",
			header: http.Header{},
			want: http.Header{
				"Authorization": {"Bearer token"},
			},
		}, {
			name:  "HeaderReplaced",
			token: "token",
			header: http.Header{
				"Authorization": {"other"},
			},
			want: http.Header{
				"Authorization": {"Bearer token"},
			},
		}, {
			name:  "OtherHeadersForwarded",
			token: "token",
			header: http.Header{
				"X-Test": {"value"},
			},
			want: http.Header{
				"Authorization": {"Bearer token"},
				"X-Test":        {"value"},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			r := httptest.NewRequest(http.MethodPost, "/", nil)
			r.Header = tc.header
			transport := httpclienttest.EchoRoundTripper()
			middleware := auth.BearerToken(tc.token)
			sut := middleware.Chain(transport)

			// Act
			resp, err := sut.RoundTrip(r)

			// Assert
			if got, want := err, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("BearerToken(...).RoundTrip(...) error = %v, want %v", got, want)
			}
			if got, want := resp.Header, tc.want; !cmp.Equal(got, want) {
				t.Errorf("BearerToken(...).RoundTrip(...) sent header mismatch (-want +got):\n%s", cmp.Diff(want, got))
			}
		})
	}
}

func TestAuthorization(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		scheme      string
		credentials string
		header      http.Header
		want        http.Header
	}{
		{
			name:        "HeaderAdded",
			scheme:      "Custom",
			credentials: "token",
			header:      http.Header{},
			want: http.Header{
				"Authorization": {"Custom token"},
			},
		}, {
			name:        "HeaderReplaced",
			scheme:      "Custom",
			credentials: "token",
			header: http.Header{
				"Authorization": {"other"},
			},
			want: http.Header{
				"Authorization": {"Custom token"},
			},
		}, {
			name:        "OtherHeadersForwarded",
			scheme:      "Custom",
			credentials: "token",
			header: http.Header{
				"X-Test": {"value"},
			},
			want: http.Header{
				"Authorization": {"Custom token"},
				"X-Test":        {"value"},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			r := httptest.NewRequest(http.MethodPost, "/", nil)
			r.Header = tc.header
			transport := httpclienttest.EchoRoundTripper()
			middleware := auth.Authorization(tc.scheme, tc.credentials)
			sut := middleware.Chain(transport)

			// Act
			resp, err := sut.RoundTrip(r)

			// Assert
			if got, want := err, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("Authorization(...).RoundTrip(...) error = %v, want %v", got, want)
			}
			if got, want := resp.Header, tc.want; !cmp.Equal(got, want) {
				t.Errorf("Authorization(...).RoundTrip(...) sent header mismatch (-want +got):\n%s", cmp.Diff(want, got))
			}
		})
	}
}

func TestAPIKey(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		key    string
		value  string
		header http.Header
		want   http.Header
	}{
		{
			name:   "HeaderAdded",
			key:    "X-Api-Key",
			value:  "secret",
			header: http.Header{},
			want: http.Header{
				"X-Api-Key": {"secret"},
			},
		}, {
			name:  "HeaderReplaced",
			key:   "X-Api-Key",
			value: "secret",
			header: http.Header{
				"X-Api-Key": {"other"},
			},
			want: http.Header{
				"X-Api-Key": {"secret"},
			},
		}, {
			name:  "OtherHeadersForwarded",
			key:   "X-Api-Key",
			value: "secret",
			header: http.Header{
				"X-Test": {"value"},
			},
			want: http.Header{
				"X-Api-Key": {"secret"},
				"X-Test":    {"value"},
			},
		}, {
			name:   "KeyCanonicalized",
			key:    "x-api-key",
			value:  "secret",
			header: http.Header{},
			want: http.Header{
				"X-Api-Key": {"secret"},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			r := httptest.NewRequest(http.MethodPost, "/", nil)
			r.Header = tc.header
			transport := httpclienttest.EchoRoundTripper()
			middleware := auth.APIKey(tc.key, tc.value)
			sut := middleware.Chain(transport)

			// Act
			resp, err := sut.RoundTrip(r)

			// Assert
			if got, want := err, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("APIKey(...).RoundTrip(...) error = %v, want %v", got, want)
			}
			if got, want := resp.Header, tc.want; !cmp.Equal(got, want) {
				t.Errorf("APIKey(...).RoundTrip(...) sent header mismatch (-want +got):\n%s", cmp.Diff(want, got))
			}
		})
	}
}
