package dispatch_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/bitwizeshift/go-http-middleware/httpserver/dispatch"
	"github.com/bitwizeshift/go-http-middleware/httpserver/httpservertest"
)

func TestLanguage(t *testing.T) {
	t.Parallel()

	// Arrange
	handler := http.HandlerFunc(serveNothing)
	wantHandler := dispatch.LanguageHandler{Language: "fr-CA", Handler: handler}

	// Act
	sut := dispatch.Language("fr-CA", handler)

	// Assert
	opts := equateFuncs()
	if got, want := sut, wantHandler; !cmp.Equal(got, want, opts) {
		t.Errorf("Language(...) mismatch (-want +got):\n%s", cmp.Diff(want, got, opts))
	}
}

func TestLanguageFunc(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		handler http.HandlerFunc
		want    dispatch.LanguageHandler
	}{
		{
			name:    "Handler",
			handler: serveNothing,
			want: dispatch.LanguageHandler{
				Language: "fr-CA",
				Handler:  http.HandlerFunc(serveNothing),
			},
		}, {
			name:    "NilHandler",
			handler: nil,
			want: dispatch.LanguageHandler{
				Language: "fr-CA",
				Handler:  nil,
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Act
			sut := dispatch.LanguageFunc("fr-CA", tc.handler)

			// Assert
			opts := equateFuncs()
			if got, want := sut, tc.want; !cmp.Equal(got, want, opts) {
				t.Errorf("LanguageFunc(...) mismatch (-want +got):\n%s", cmp.Diff(want, got, opts))
			}
		})
	}
}

func TestByAcceptLanguage(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		handlers   []dispatch.LanguageHandler
		header     http.Header
		wantStatus int
		wantHeader http.Header
		wantBody   string
	}{
		{
			name: "Match",
			handlers: []dispatch.LanguageHandler{
				dispatch.Language("en", httpservertest.BodyHandler("hello")),
				dispatch.Language("fr", httpservertest.BodyHandler("bonjour")),
			},
			header:     http.Header{"Accept-Language": {"fr"}},
			wantStatus: http.StatusOK,
			wantHeader: http.Header{
				"Vary":             {"Accept-Language"},
				"Content-Language": {"fr"},
				"Content-Type":     {"text/plain; charset=utf-8"},
			},
			wantBody: "bonjour",
		}, {
			name: "HigherQuality",
			handlers: []dispatch.LanguageHandler{
				dispatch.Language("en", httpservertest.BodyHandler("hello")),
				dispatch.Language("fr", httpservertest.BodyHandler("bonjour")),
			},
			header:     http.Header{"Accept-Language": {"en;q=0.5, fr;q=0.8"}},
			wantStatus: http.StatusOK,
			wantHeader: http.Header{
				"Vary":             {"Accept-Language"},
				"Content-Language": {"fr"},
				"Content-Type":     {"text/plain; charset=utf-8"},
			},
			wantBody: "bonjour",
		}, {
			name: "HigherQualitySecondLine",
			handlers: []dispatch.LanguageHandler{
				dispatch.Language("en", httpservertest.BodyHandler("hello")),
				dispatch.Language("fr", httpservertest.BodyHandler("bonjour")),
			},
			header:     http.Header{"Accept-Language": {"en;q=0.5", "fr"}},
			wantStatus: http.StatusOK,
			wantHeader: http.Header{
				"Vary":             {"Accept-Language"},
				"Content-Language": {"fr"},
				"Content-Type":     {"text/plain; charset=utf-8"},
			},
			wantBody: "bonjour",
		}, {
			name: "EqualQuality",
			handlers: []dispatch.LanguageHandler{
				dispatch.Language("en", httpservertest.BodyHandler("hello")),
				dispatch.Language("fr", httpservertest.BodyHandler("bonjour")),
			},
			header:     http.Header{"Accept-Language": {"fr, en"}},
			wantStatus: http.StatusOK,
			wantHeader: http.Header{
				"Vary":             {"Accept-Language"},
				"Content-Language": {"fr"},
				"Content-Type":     {"text/plain; charset=utf-8"},
			},
			wantBody: "bonjour",
		}, {
			name: "LessSpecificTag",
			handlers: []dispatch.LanguageHandler{
				dispatch.Language("en", httpservertest.BodyHandler("hello")),
				dispatch.Language("fr", httpservertest.BodyHandler("bonjour")),
			},
			header:     http.Header{"Accept-Language": {"fr-CA"}},
			wantStatus: http.StatusOK,
			wantHeader: http.Header{
				"Vary":             {"Accept-Language"},
				"Content-Language": {"fr"},
				"Content-Type":     {"text/plain; charset=utf-8"},
			},
			wantBody: "bonjour",
		}, {
			name: "RegisteredInMixedCase",
			handlers: []dispatch.LanguageHandler{
				dispatch.Language("fr-CA", httpservertest.BodyHandler("allo")),
			},
			header:     http.Header{"Accept-Language": {"FR-ca"}},
			wantStatus: http.StatusOK,
			wantHeader: http.Header{
				"Vary":             {"Accept-Language"},
				"Content-Language": {"fr-CA"},
				"Content-Type":     {"text/plain; charset=utf-8"},
			},
			wantBody: "allo",
		}, {
			name: "Wildcard",
			handlers: []dispatch.LanguageHandler{
				dispatch.Language("en", httpservertest.BodyHandler("hello")),
				dispatch.Language("fr", httpservertest.BodyHandler("bonjour")),
			},
			header:     http.Header{"Accept-Language": {"de, *;q=0.1"}},
			wantStatus: http.StatusOK,
			wantHeader: http.Header{
				"Vary":             {"Accept-Language"},
				"Content-Language": {"en"},
				"Content-Type":     {"text/plain; charset=utf-8"},
			},
			wantBody: "hello",
		}, {
			name: "Missing",
			handlers: []dispatch.LanguageHandler{
				dispatch.Language("en", httpservertest.BodyHandler("hello")),
				dispatch.Language("fr", httpservertest.BodyHandler("bonjour")),
			},
			header:     nil,
			wantStatus: http.StatusOK,
			wantHeader: http.Header{
				"Vary":             {"Accept-Language"},
				"Content-Language": {"en"},
				"Content-Type":     {"text/plain; charset=utf-8"},
			},
			wantBody: "hello",
		}, {
			name: "InvalidRangeSkipped",
			handlers: []dispatch.LanguageHandler{
				dispatch.Language("en", httpservertest.BodyHandler("hello")),
				dispatch.Language("fr", httpservertest.BodyHandler("bonjour")),
			},
			header:     http.Header{"Accept-Language": {"en_US, fr;q=0.1"}},
			wantStatus: http.StatusOK,
			wantHeader: http.Header{
				"Vary":             {"Accept-Language"},
				"Content-Language": {"fr"},
				"Content-Type":     {"text/plain; charset=utf-8"},
			},
			wantBody: "bonjour",
		}, {
			name: "NilHandlerSkipped",
			handlers: []dispatch.LanguageHandler{
				dispatch.Language("en", nil),
				dispatch.Language("fr", httpservertest.BodyHandler("bonjour")),
			},
			header:     http.Header{"Accept-Language": {"*"}},
			wantStatus: http.StatusOK,
			wantHeader: http.Header{
				"Vary":             {"Accept-Language"},
				"Content-Language": {"fr"},
				"Content-Type":     {"text/plain; charset=utf-8"},
			},
			wantBody: "bonjour",
		}, {
			name: "NotAcceptable",
			handlers: []dispatch.LanguageHandler{
				dispatch.Language("en", httpservertest.BodyHandler("hello")),
				dispatch.Language("fr", httpservertest.BodyHandler("bonjour")),
			},
			header:     http.Header{"Accept-Language": {"de"}},
			wantStatus: http.StatusNotAcceptable,
			wantHeader: http.Header{
				"Vary":                   {"Accept-Language"},
				"Content-Type":           {"text/plain; charset=utf-8"},
				"X-Content-Type-Options": {"nosniff"},
			},
			wantBody: statusBody(http.StatusNotAcceptable),
		}, {
			name: "Rejected",
			handlers: []dispatch.LanguageHandler{
				dispatch.Language("en", httpservertest.BodyHandler("hello")),
			},
			header:     http.Header{"Accept-Language": {"*, en;q=0"}},
			wantStatus: http.StatusNotAcceptable,
			wantHeader: http.Header{
				"Vary":                   {"Accept-Language"},
				"Content-Type":           {"text/plain; charset=utf-8"},
				"X-Content-Type-Options": {"nosniff"},
			},
			wantBody: statusBody(http.StatusNotAcceptable),
		}, {
			name: "NilHandler",
			handlers: []dispatch.LanguageHandler{
				dispatch.Language("en", nil),
			},
			header:     http.Header{"Accept-Language": {"en"}},
			wantStatus: http.StatusNotAcceptable,
			wantHeader: http.Header{
				"Vary":                   {"Accept-Language"},
				"Content-Type":           {"text/plain; charset=utf-8"},
				"X-Content-Type-Options": {"nosniff"},
			},
			wantBody: statusBody(http.StatusNotAcceptable),
		}, {
			name:       "NoHandlers",
			handlers:   nil,
			header:     nil,
			wantStatus: http.StatusNotAcceptable,
			wantHeader: http.Header{
				"Vary":                   {"Accept-Language"},
				"Content-Type":           {"text/plain; charset=utf-8"},
				"X-Content-Type-Options": {"nosniff"},
			},
			wantBody: statusBody(http.StatusNotAcceptable),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := dispatch.ByAcceptLanguage(tc.handlers...)
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.Header = tc.header
			w := httptest.NewRecorder()

			// Act
			sut.ServeHTTP(w, r)

			// Assert
			if got, want := w.Code, tc.wantStatus; !cmp.Equal(got, want) {
				t.Fatalf("ServeHTTP(...) = %d, want %d", got, want)
			}
			if got, want := w.Header(), tc.wantHeader; !cmp.Equal(got, want) {
				t.Errorf("ServeHTTP(...) header mismatch (-want +got):\n%s", cmp.Diff(want, got))
			}
			if got, want := w.Body.String(), tc.wantBody; !cmp.Equal(got, want) {
				t.Errorf("ServeHTTP(...) = %q, want %q", got, want)
			}
		})
	}
}
