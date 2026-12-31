package validate_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/bitwizeshift/go-http-middleware/httpserver/httpservertest"
	"github.com/bitwizeshift/go-http-middleware/httpserver/validate"
)

func statusBody(status int) string {
	return http.StatusText(status) + "\n"
}

func TestPrintablePath(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		target     string
		wantStatus int
		wantBody   string
	}{
		{
			name:       "ASCII",
			target:     "/users/1",
			wantStatus: http.StatusOK,
			wantBody:   "next",
		}, {
			name:       "EncodedUnicodeLetter",
			target:     "/caf%C3%A9",
			wantStatus: http.StatusOK,
			wantBody:   "next",
		}, {
			name:       "EncodedSpace",
			target:     "/a%20b",
			wantStatus: http.StatusOK,
			wantBody:   "next",
		}, {
			name:       "EncodedNull",
			target:     "/a%00b",
			wantStatus: http.StatusBadRequest,
			wantBody:   statusBody(http.StatusBadRequest),
		}, {
			name:       "EncodedNewline",
			target:     "/a%0Ab",
			wantStatus: http.StatusBadRequest,
			wantBody:   statusBody(http.StatusBadRequest),
		}, {
			name:       "EncodedZeroWidthSpace",
			target:     "/a%E2%80%8Bb",
			wantStatus: http.StatusBadRequest,
			wantBody:   statusBody(http.StatusBadRequest),
		}, {
			name:       "EncodedInvalidUTF8",
			target:     "/a%FFb",
			wantStatus: http.StatusBadRequest,
			wantBody:   statusBody(http.StatusBadRequest),
		}, {
			name:       "EncodedNullInQuery",
			target:     "/users?name=%00",
			wantStatus: http.StatusOK,
			wantBody:   "next",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			next := httpservertest.BodyHandler("next")
			sut := validate.PrintablePath().Chain(next)
			r := httptest.NewRequest(http.MethodGet, tc.target, nil)
			w := httptest.NewRecorder()

			// Act
			sut.ServeHTTP(w, r)

			// Assert
			if got, want := w.Code, tc.wantStatus; !cmp.Equal(got, want) {
				t.Fatalf("ServeHTTP(...) = %d, want %d", got, want)
			}
			if got, want := w.Body.String(), tc.wantBody; !cmp.Equal(got, want) {
				t.Errorf("ServeHTTP(...) = %q, want %q", got, want)
			}
		})
	}
}

func TestContentType(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		contentTypes []string
		header       http.Header
		wantStatus   int
		wantBody     string
	}{
		{
			name:         "Match",
			contentTypes: []string{"application/json"},
			header:       http.Header{"Content-Type": {"application/json"}},
			wantStatus:   http.StatusOK,
			wantBody:     "next",
		}, {
			name:         "MatchesLaterContentType",
			contentTypes: []string{"application/json", "text/plain"},
			header:       http.Header{"Content-Type": {"text/plain"}},
			wantStatus:   http.StatusOK,
			wantBody:     "next",
		}, {
			name:         "HeaderWithParameter",
			contentTypes: []string{"application/json"},
			header:       http.Header{"Content-Type": {"application/json; charset=utf-8"}},
			wantStatus:   http.StatusOK,
			wantBody:     "next",
		}, {
			name:         "HeaderInMixedCase",
			contentTypes: []string{"application/json"},
			header:       http.Header{"Content-Type": {"Application/JSON"}},
			wantStatus:   http.StatusOK,
			wantBody:     "next",
		}, {
			name:         "ConfiguredInMixedCaseWithSpaces",
			contentTypes: []string{" Application/JSON "},
			header:       http.Header{"Content-Type": {"application/json"}},
			wantStatus:   http.StatusOK,
			wantBody:     "next",
		}, {
			name:         "Mismatch",
			contentTypes: []string{"application/json"},
			header:       http.Header{"Content-Type": {"text/plain"}},
			wantStatus:   http.StatusUnsupportedMediaType,
			wantBody:     statusBody(http.StatusUnsupportedMediaType),
		}, {
			name:         "NoHeader",
			contentTypes: []string{"application/json"},
			header:       http.Header{},
			wantStatus:   http.StatusUnsupportedMediaType,
			wantBody:     statusBody(http.StatusUnsupportedMediaType),
		}, {
			name:         "RepeatedHeader",
			contentTypes: []string{"application/json"},
			header:       http.Header{"Content-Type": {"application/json", "application/json"}},
			wantStatus:   http.StatusUnsupportedMediaType,
			wantBody:     statusBody(http.StatusUnsupportedMediaType),
		}, {
			name:         "MalformedParameter",
			contentTypes: []string{"application/json"},
			header:       http.Header{"Content-Type": {"application/json; charset"}},
			wantStatus:   http.StatusUnsupportedMediaType,
			wantBody:     statusBody(http.StatusUnsupportedMediaType),
		}, {
			name:         "NoContentTypesConfigured",
			contentTypes: nil,
			header:       http.Header{"Content-Type": {"application/json"}},
			wantStatus:   http.StatusInternalServerError,
			wantBody:     statusBody(http.StatusInternalServerError),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			next := httpservertest.BodyHandler("next")
			sut := validate.ContentType(tc.contentTypes...).Chain(next)
			r := httptest.NewRequest(http.MethodPost, "/", nil)
			r.Header = tc.header
			w := httptest.NewRecorder()

			// Act
			sut.ServeHTTP(w, r)

			// Assert
			if got, want := w.Code, tc.wantStatus; !cmp.Equal(got, want) {
				t.Fatalf("ServeHTTP(...) = %d, want %d", got, want)
			}
			if got, want := w.Body.String(), tc.wantBody; !cmp.Equal(got, want) {
				t.Errorf("ServeHTTP(...) = %q, want %q", got, want)
			}
		})
	}
}

func TestQuerySyntax(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		target     string
		wantStatus int
		wantBody   string
	}{
		{
			name:       "NoQuery",
			target:     "/users",
			wantStatus: http.StatusOK,
			wantBody:   "next",
		}, {
			name:       "ValidParameters",
			target:     "/users?name=a%20b&page=2",
			wantStatus: http.StatusOK,
			wantBody:   "next",
		}, {
			name:       "InvalidEscapeInKey",
			target:     "/users?%zz=a",
			wantStatus: http.StatusBadRequest,
			wantBody:   statusBody(http.StatusBadRequest),
		}, {
			name:       "InvalidEscapeInValue",
			target:     "/users?name=%zz",
			wantStatus: http.StatusBadRequest,
			wantBody:   statusBody(http.StatusBadRequest),
		}, {
			name:       "InvalidParameterAfterValidParameter",
			target:     "/users?page=2&name=%zz",
			wantStatus: http.StatusBadRequest,
			wantBody:   statusBody(http.StatusBadRequest),
		}, {
			name:       "SemicolonSeparator",
			target:     "/users?name=a;page=2",
			wantStatus: http.StatusBadRequest,
			wantBody:   statusBody(http.StatusBadRequest),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			next := httpservertest.BodyHandler("next")
			sut := validate.QuerySyntax().Chain(next)
			r := httptest.NewRequest(http.MethodGet, tc.target, nil)
			w := httptest.NewRecorder()

			// Act
			sut.ServeHTTP(w, r)

			// Assert
			if got, want := w.Code, tc.wantStatus; !cmp.Equal(got, want) {
				t.Fatalf("ServeHTTP(...) = %d, want %d", got, want)
			}
			if got, want := w.Body.String(), tc.wantBody; !cmp.Equal(got, want) {
				t.Errorf("ServeHTTP(...) = %q, want %q", got, want)
			}
		})
	}
}
