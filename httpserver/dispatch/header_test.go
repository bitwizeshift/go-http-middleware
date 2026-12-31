package dispatch_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/bitwizeshift/go-http-middleware/httpserver/dispatch"
	"github.com/bitwizeshift/go-http-middleware/httpserver/httpservertest"
)

func TestHeaderValue(t *testing.T) {
	t.Parallel()

	// Arrange
	handler := http.HandlerFunc(serveNothing)
	wantHandler := dispatch.HeaderValueHandler{
		Value:   "v1",
		Handler: handler,
	}

	// Act
	sut := dispatch.HeaderValue("v1", handler)

	// Assert
	opts := equateFuncs()
	if got, want := sut, wantHandler; !cmp.Equal(got, want, opts) {
		t.Errorf("HeaderValue(...) mismatch (-want +got):\n%s", cmp.Diff(want, got, opts))
	}
}

func TestHeaderValueFunc(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		handler http.HandlerFunc
		want    dispatch.HeaderValueHandler
	}{
		{
			name:    "Handler",
			handler: serveNothing,
			want: dispatch.HeaderValueHandler{
				Value:   "v1",
				Handler: http.HandlerFunc(serveNothing),
			},
		}, {
			name:    "NilHandler",
			handler: nil,
			want: dispatch.HeaderValueHandler{
				Value:   "v1",
				Handler: nil,
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Act
			sut := dispatch.HeaderValueFunc("v1", tc.handler)

			// Assert
			opts := equateFuncs()
			if got, want := sut, tc.want; !cmp.Equal(got, want, opts) {
				t.Errorf("HeaderValueFunc(...) mismatch (-want +got):\n%s", cmp.Diff(want, got, opts))
			}
		})
	}
}

func TestByHeader(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		field      string
		handlers   []dispatch.HeaderValueHandler
		header     http.Header
		wantStatus int
		wantHeader http.Header
		wantBody   string
	}{
		{
			name:  "Match",
			field: "X-Version",
			handlers: []dispatch.HeaderValueHandler{
				dispatch.HeaderValue("v1", httpservertest.BodyHandler("one")),
				dispatch.HeaderValue("v2", httpservertest.BodyHandler("two")),
			},
			header:     http.Header{"X-Version": {"v2"}},
			wantStatus: http.StatusOK,
			wantHeader: http.Header{
				"Vary":         {"X-Version"},
				"Content-Type": {"text/plain; charset=utf-8"},
			},
			wantBody: "two",
		}, {
			name:  "FieldInLowerCase",
			field: "x-version",
			handlers: []dispatch.HeaderValueHandler{
				dispatch.HeaderValue("v1", httpservertest.BodyHandler("one")),
				dispatch.HeaderValue("v2", httpservertest.BodyHandler("two")),
			},
			header:     http.Header{"X-Version": {"v2"}},
			wantStatus: http.StatusOK,
			wantHeader: http.Header{
				"Vary":         {"X-Version"},
				"Content-Type": {"text/plain; charset=utf-8"},
			},
			wantBody: "two",
		}, {
			name:  "RequestWithSpaces",
			field: "X-Version",
			handlers: []dispatch.HeaderValueHandler{
				dispatch.HeaderValue("v1", httpservertest.BodyHandler("one")),
				dispatch.HeaderValue("v2", httpservertest.BodyHandler("two")),
			},
			header:     http.Header{"X-Version": {" v2\t"}},
			wantStatus: http.StatusOK,
			wantHeader: http.Header{
				"Vary":         {"X-Version"},
				"Content-Type": {"text/plain; charset=utf-8"},
			},
			wantBody: "two",
		}, {
			name:  "RegisteredWithSpaces",
			field: "X-Version",
			handlers: []dispatch.HeaderValueHandler{
				dispatch.HeaderValue(" v1\t", httpservertest.BodyHandler("one")),
			},
			header:     http.Header{"X-Version": {"v1"}},
			wantStatus: http.StatusOK,
			wantHeader: http.Header{
				"Vary":         {"X-Version"},
				"Content-Type": {"text/plain; charset=utf-8"},
			},
			wantBody: "one",
		}, {
			name:  "ValueWithComma",
			field: "X-Version",
			handlers: []dispatch.HeaderValueHandler{
				dispatch.HeaderValue("v1", httpservertest.BodyHandler("one")),
				dispatch.HeaderValue("v1,v2", httpservertest.BodyHandler("both")),
			},
			header:     http.Header{"X-Version": {"v1,v2"}},
			wantStatus: http.StatusOK,
			wantHeader: http.Header{
				"Vary":         {"X-Version"},
				"Content-Type": {"text/plain; charset=utf-8"},
			},
			wantBody: "both",
		}, {
			name:  "DuplicateRegistration",
			field: "X-Version",
			handlers: []dispatch.HeaderValueHandler{
				dispatch.HeaderValue("v1", httpservertest.BodyHandler("first")),
				dispatch.HeaderValue("v1", httpservertest.BodyHandler("last")),
			},
			header:     http.Header{"X-Version": {"v1"}},
			wantStatus: http.StatusOK,
			wantHeader: http.Header{
				"Vary":         {"X-Version"},
				"Content-Type": {"text/plain; charset=utf-8"},
			},
			wantBody: "last",
		}, {
			name:  "UnknownValue",
			field: "X-Version",
			handlers: []dispatch.HeaderValueHandler{
				dispatch.HeaderValue("v1", httpservertest.BodyHandler("one")),
				dispatch.HeaderValue("v2", httpservertest.BodyHandler("two")),
			},
			header:     http.Header{"X-Version": {"v3"}},
			wantStatus: http.StatusNotFound,
			wantHeader: http.Header{
				"Vary":                   {"X-Version"},
				"Content-Type":           {"text/plain; charset=utf-8"},
				"X-Content-Type-Options": {"nosniff"},
			},
			wantBody: "404 page not found\n",
		}, {
			name:  "Missing",
			field: "X-Version",
			handlers: []dispatch.HeaderValueHandler{
				dispatch.HeaderValue("v1", httpservertest.BodyHandler("one")),
				dispatch.HeaderValue("v2", httpservertest.BodyHandler("two")),
			},
			header:     nil,
			wantStatus: http.StatusNotFound,
			wantHeader: http.Header{
				"Vary":                   {"X-Version"},
				"Content-Type":           {"text/plain; charset=utf-8"},
				"X-Content-Type-Options": {"nosniff"},
			},
			wantBody: "404 page not found\n",
		}, {
			name:  "Repeated",
			field: "X-Version",
			handlers: []dispatch.HeaderValueHandler{
				dispatch.HeaderValue("v1", httpservertest.BodyHandler("one")),
				dispatch.HeaderValue("v2", httpservertest.BodyHandler("two")),
			},
			header:     http.Header{"X-Version": {"v1", "v1"}},
			wantStatus: http.StatusNotFound,
			wantHeader: http.Header{
				"Vary":                   {"X-Version"},
				"Content-Type":           {"text/plain; charset=utf-8"},
				"X-Content-Type-Options": {"nosniff"},
			},
			wantBody: "404 page not found\n",
		}, {
			name:  "NilHandler",
			field: "X-Version",
			handlers: []dispatch.HeaderValueHandler{
				dispatch.HeaderValue("v1", nil),
			},
			header:     http.Header{"X-Version": {"v1"}},
			wantStatus: http.StatusNotFound,
			wantHeader: http.Header{
				"Vary":                   {"X-Version"},
				"Content-Type":           {"text/plain; charset=utf-8"},
				"X-Content-Type-Options": {"nosniff"},
			},
			wantBody: "404 page not found\n",
		}, {
			name:       "NoHandlers",
			field:      "X-Version",
			handlers:   nil,
			header:     http.Header{"X-Version": {"v1"}},
			wantStatus: http.StatusNotFound,
			wantHeader: http.Header{
				"Vary":                   {"X-Version"},
				"Content-Type":           {"text/plain; charset=utf-8"},
				"X-Content-Type-Options": {"nosniff"},
			},
			wantBody: "404 page not found\n",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := dispatch.ByHeader(tc.field, tc.handlers...)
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
