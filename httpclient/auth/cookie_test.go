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

func TestCookie(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		cookie  string
		value   string
		header  http.Header
		want    *http.Response
		wantErr error
	}{
		{
			name:   "NoCookies",
			cookie: "session",
			value:  "token",
			header: http.Header{
				"X-Test": {"value"},
			},
			want: &http.Response{
				Header: http.Header{
					"Cookie": {"session=token"},
					"X-Test": {"value"},
				},
			},
			wantErr: nil,
		}, {
			name:   "OtherCookiesKept",
			cookie: "session",
			value:  "token",
			header: http.Header{
				"Cookie": {"theme=dark; lang=en"},
			},
			want: &http.Response{
				Header: http.Header{
					"Cookie": {"theme=dark; lang=en; session=token"},
				},
			},
			wantErr: nil,
		}, {
			name:   "SameNameAppended",
			cookie: "session",
			value:  "token",
			header: http.Header{
				"Cookie": {"session=other"},
			},
			want: &http.Response{
				Header: http.Header{
					"Cookie": {"session=other; session=token"},
				},
			},
			wantErr: nil,
		}, {
			name:   "Base64PaddingKept",
			cookie: "session",
			value:  "dG9rZW4+Lw==",
			header: http.Header{},
			want: &http.Response{
				Header: http.Header{
					"Cookie": {"session=dG9rZW4+Lw=="},
				},
			},
			wantErr: nil,
		}, {
			name:   "ValueWithSpaceQuoted",
			cookie: "session",
			value:  "my token",
			header: http.Header{},
			want: &http.Response{
				Header: http.Header{
					"Cookie": {`session="my token"`},
				},
			},
			wantErr: nil,
		}, {
			name:   "ValueCannotAddCookie",
			cookie: "session",
			value:  "token;admin=true",
			header: http.Header{},
			want: &http.Response{
				Header: http.Header{
					"Cookie": {"session=tokenadmin=true"},
				},
			},
			wantErr: nil,
		}, {
			name:    "EmptyValue",
			cookie:  "session",
			value:   "",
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
			middleware := auth.Cookie(tc.cookie, tc.value)
			sut := middleware.Chain(transport)

			// Act
			resp, err := sut.RoundTrip(r)

			// Assert
			opts := compareHeaders()
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("Cookie(...).RoundTrip(...) error = %v, want %v", got, want)
			}
			if got, want := resp, tc.want; !cmp.Equal(got, want, opts) {
				t.Errorf("Cookie(...).RoundTrip(...) mismatch (-want +got):\n%s", cmp.Diff(want, got, opts))
			}
		})
	}
}

func TestCookieSource(t *testing.T) {
	t.Parallel()

	testErr := errors.New("test error")

	testCases := []struct {
		name    string
		cookie  string
		source  auth.TokenSource
		header  http.Header
		want    *http.Response
		wantErr error
	}{
		{
			name:   "TokenAdded",
			cookie: "session",
			source: auth.FixedToken("token"),
			header: http.Header{
				"Cookie": {"theme=dark"},
				"X-Test": {"value"},
			},
			want: &http.Response{
				Header: http.Header{
					"Cookie": {"theme=dark; session=token"},
					"X-Test": {"value"},
				},
			},
			wantErr: nil,
		}, {
			name:    "SourceFails",
			cookie:  "session",
			source:  authtest.ErrTokenSource(testErr),
			header:  http.Header{},
			want:    nil,
			wantErr: testErr,
		}, {
			name:    "EmptyToken",
			cookie:  "session",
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
			middleware := auth.CookieSource(tc.cookie, tc.source)
			sut := middleware.Chain(transport)

			// Act
			resp, err := sut.RoundTrip(r)

			// Assert
			opts := compareHeaders()
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("CookieSource(...).RoundTrip(...) error = %v, want %v", got, want)
			}
			if got, want := resp, tc.want; !cmp.Equal(got, want, opts) {
				t.Errorf("CookieSource(...).RoundTrip(...) mismatch (-want +got):\n%s", cmp.Diff(want, got, opts))
			}
		})
	}
}
