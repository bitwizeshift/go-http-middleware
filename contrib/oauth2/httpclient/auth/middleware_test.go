package auth_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"golang.org/x/oauth2"

	"github.com/bitwizeshift/go-http-middleware/contrib/oauth2/httpclient/auth"
	"github.com/bitwizeshift/go-http-middleware/httpclient/httpclienttest"
)

// errTokenSource is an [oauth2.TokenSource] that returns err for every call.
type errTokenSource struct {
	err error
}

func (ets errTokenSource) Token() (*oauth2.Token, error) {
	return nil, ets.err
}

var _ oauth2.TokenSource = (*errTokenSource)(nil)

func newRequest(header http.Header) *http.Request {
	r := httptest.NewRequest(http.MethodGet, "http://example.com/", nil)
	r.Header = header
	return r
}

// compareResponses returns a [cmp.Option] that compares two responses by
// identity.
func compareResponses() cmp.Option {
	return cmp.Comparer(func(lhs, rhs *http.Response) bool {
		return lhs == rhs
	})
}

func TestAuthenticate(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		token  *oauth2.Token
		header http.Header
		want   http.Header
	}{
		{
			name:   "DefaultTokenType",
			token:  &oauth2.Token{AccessToken: "token"},
			header: http.Header{},
			want:   http.Header{"Authorization": {"Bearer token"}},
		}, {
			name:   "CustomTokenType",
			token:  &oauth2.Token{AccessToken: "token", TokenType: "DPoP"},
			header: http.Header{},
			want:   http.Header{"Authorization": {"DPoP token"}},
		}, {
			name:   "AuthorizationReplaced",
			token:  &oauth2.Token{AccessToken: "token"},
			header: http.Header{"Authorization": {"Bearer other"}},
			want:   http.Header{"Authorization": {"Bearer token"}},
		}, {
			name:   "OtherHeadersForwarded",
			token:  &oauth2.Token{AccessToken: "token"},
			header: http.Header{"X-Test": {"value"}},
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
			source := oauth2.StaticTokenSource(tc.token)
			handler := httpclienttest.EchoRoundTripper()
			middleware := auth.Authenticate(source)
			sut := middleware.Chain(handler)
			r := newRequest(tc.header)

			// Act
			resp, err := sut.RoundTrip(r)

			// Assert
			if got, want := err, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("Authenticate(...).RoundTrip(...) error = %v, want %v", got, want)
			}
			if got, want := resp.Header, tc.want; !cmp.Equal(got, want) {
				t.Errorf("Authenticate(...).RoundTrip(...) header mismatch (-want +got):\n%s", cmp.Diff(want, got))
			}
		})
	}
}

func TestAuthenticate_SourceFails_ReturnsSourceError(t *testing.T) {
	t.Parallel()

	// Arrange
	errTest := errors.New("test error")
	source := errTokenSource{err: errTest}
	sut := auth.Authenticate(source).Chain(httpclienttest.EchoRoundTripper())
	r := newRequest(http.Header{})
	var wantResponse *http.Response

	// Act
	resp, err := sut.RoundTrip(r)

	// Assert
	if got, want := err, errTest; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("Authenticate(...).RoundTrip(...) error = %v, want %v", got, want)
	}
	if got, want := resp, wantResponse; !cmp.Equal(got, want, compareResponses()) {
		t.Errorf("Authenticate(...).RoundTrip(...) = %v, want %v", got, want)
	}
}
