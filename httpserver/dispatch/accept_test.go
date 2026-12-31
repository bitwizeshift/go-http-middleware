package dispatch_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/bitwizeshift/go-http-middleware/httpserver/dispatch"
	"github.com/bitwizeshift/go-http-middleware/httpserver/httpservertest"
)

func TestMediaType(t *testing.T) {
	t.Parallel()

	// Arrange
	handler := http.HandlerFunc(serveNothing)
	wantHandler := dispatch.MediaTypeHandler{
		MediaType: "application/json",
		Handler:   handler,
	}

	// Act
	sut := dispatch.MediaType("application/json", handler)

	// Assert
	opts := equateFuncs()
	if got, want := sut, wantHandler; !cmp.Equal(got, want, opts) {
		t.Errorf("MediaType(...) mismatch (-want +got):\n%s", cmp.Diff(want, got, opts))
	}
}

func TestMediaTypeFunc(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		handler http.HandlerFunc
		want    dispatch.MediaTypeHandler
	}{
		{
			name:    "Handler",
			handler: serveNothing,
			want: dispatch.MediaTypeHandler{
				MediaType: "application/json",
				Handler:   http.HandlerFunc(serveNothing),
			},
		}, {
			name:    "NilHandler",
			handler: nil,
			want: dispatch.MediaTypeHandler{
				MediaType: "application/json",
				Handler:   nil,
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Act
			sut := dispatch.MediaTypeFunc("application/json", tc.handler)

			// Assert
			opts := equateFuncs()
			if got, want := sut, tc.want; !cmp.Equal(got, want, opts) {
				t.Errorf("MediaTypeFunc(...) mismatch (-want +got):\n%s", cmp.Diff(want, got, opts))
			}
		})
	}
}

func TestByAccept(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		handlers   []dispatch.MediaTypeHandler
		header     http.Header
		wantStatus int
		wantHeader http.Header
		wantBody   string
	}{
		{
			name: "Match",
			handlers: []dispatch.MediaTypeHandler{
				dispatch.MediaType("application/json", httpservertest.BodyHandler("json")),
				dispatch.MediaType("application/xml", httpservertest.BodyHandler("xml")),
			},
			header:     http.Header{"Accept": {"application/xml"}},
			wantStatus: http.StatusOK,
			wantHeader: http.Header{
				"Vary":         {"Accept"},
				"Content-Type": {"application/xml"},
			},
			wantBody: "xml",
		}, {
			name: "HigherQuality",
			handlers: []dispatch.MediaTypeHandler{
				dispatch.MediaType("application/json", httpservertest.BodyHandler("json")),
				dispatch.MediaType("application/xml", httpservertest.BodyHandler("xml")),
			},
			header:     http.Header{"Accept": {"application/json;q=0.5, application/xml;q=0.8"}},
			wantStatus: http.StatusOK,
			wantHeader: http.Header{
				"Vary":         {"Accept"},
				"Content-Type": {"application/xml"},
			},
			wantBody: "xml",
		}, {
			name: "HigherQualitySecondLine",
			handlers: []dispatch.MediaTypeHandler{
				dispatch.MediaType("application/json", httpservertest.BodyHandler("json")),
				dispatch.MediaType("application/xml", httpservertest.BodyHandler("xml")),
			},
			header:     http.Header{"Accept": {"application/json;q=0.5", "application/xml"}},
			wantStatus: http.StatusOK,
			wantHeader: http.Header{
				"Vary":         {"Accept"},
				"Content-Type": {"application/xml"},
			},
			wantBody: "xml",
		}, {
			name: "MostSpecificRange",
			handlers: []dispatch.MediaTypeHandler{
				dispatch.MediaType("application/json", httpservertest.BodyHandler("json")),
				dispatch.MediaType("application/xml", httpservertest.BodyHandler("xml")),
			},
			header:     http.Header{"Accept": {"application/*, application/json;q=0.1"}},
			wantStatus: http.StatusOK,
			wantHeader: http.Header{
				"Vary":         {"Accept"},
				"Content-Type": {"application/xml"},
			},
			wantBody: "xml",
		}, {
			name: "EqualQuality",
			handlers: []dispatch.MediaTypeHandler{
				dispatch.MediaType("application/json", httpservertest.BodyHandler("json")),
				dispatch.MediaType("application/xml", httpservertest.BodyHandler("xml")),
			},
			header:     http.Header{"Accept": {"application/xml, application/json"}},
			wantStatus: http.StatusOK,
			wantHeader: http.Header{
				"Vary":         {"Accept"},
				"Content-Type": {"application/json"},
			},
			wantBody: "json",
		}, {
			name: "Missing",
			handlers: []dispatch.MediaTypeHandler{
				dispatch.MediaType("application/json", httpservertest.BodyHandler("json")),
				dispatch.MediaType("application/xml", httpservertest.BodyHandler("xml")),
			},
			header:     nil,
			wantStatus: http.StatusOK,
			wantHeader: http.Header{
				"Vary":         {"Accept"},
				"Content-Type": {"application/json"},
			},
			wantBody: "json",
		}, {
			name: "NilHandlerSkipped",
			handlers: []dispatch.MediaTypeHandler{
				dispatch.MediaType("application/json", nil),
				dispatch.MediaType("application/xml", httpservertest.BodyHandler("xml")),
			},
			header:     http.Header{"Accept": {"*/*"}},
			wantStatus: http.StatusOK,
			wantHeader: http.Header{
				"Vary":         {"Accept"},
				"Content-Type": {"application/xml"},
			},
			wantBody: "xml",
		}, {
			name: "InvalidOfferSkipped",
			handlers: []dispatch.MediaTypeHandler{
				dispatch.MediaType("application", httpservertest.BodyHandler("invalid")),
				dispatch.MediaType("application/xml", httpservertest.BodyHandler("xml")),
			},
			header:     http.Header{"Accept": {"*/*"}},
			wantStatus: http.StatusOK,
			wantHeader: http.Header{
				"Vary":         {"Accept"},
				"Content-Type": {"application/xml"},
			},
			wantBody: "xml",
		}, {
			name: "RegisteredWithParameter",
			handlers: []dispatch.MediaTypeHandler{
				dispatch.MediaType("text/html; charset=UTF-8", httpservertest.BodyHandler("html")),
			},
			header:     http.Header{"Accept": {"text/html"}},
			wantStatus: http.StatusOK,
			wantHeader: http.Header{
				"Vary":         {"Accept"},
				"Content-Type": {"text/html; charset=UTF-8"},
			},
			wantBody: "html",
		}, {
			name: "NotAcceptable",
			handlers: []dispatch.MediaTypeHandler{
				dispatch.MediaType("application/json", httpservertest.BodyHandler("json")),
				dispatch.MediaType("application/xml", httpservertest.BodyHandler("xml")),
			},
			header:     http.Header{"Accept": {"text/plain"}},
			wantStatus: http.StatusNotAcceptable,
			wantHeader: http.Header{
				"Vary":                   {"Accept"},
				"Content-Type":           {"text/plain; charset=utf-8"},
				"X-Content-Type-Options": {"nosniff"},
			},
			wantBody: statusBody(http.StatusNotAcceptable),
		}, {
			name: "Rejected",
			handlers: []dispatch.MediaTypeHandler{
				dispatch.MediaType("application/json", httpservertest.BodyHandler("json")),
			},
			header:     http.Header{"Accept": {"*/*, application/json;q=0"}},
			wantStatus: http.StatusNotAcceptable,
			wantHeader: http.Header{
				"Vary":                   {"Accept"},
				"Content-Type":           {"text/plain; charset=utf-8"},
				"X-Content-Type-Options": {"nosniff"},
			},
			wantBody: statusBody(http.StatusNotAcceptable),
		}, {
			name: "NilHandler",
			handlers: []dispatch.MediaTypeHandler{
				dispatch.MediaType("application/json", nil),
			},
			header:     http.Header{"Accept": {"application/json"}},
			wantStatus: http.StatusNotAcceptable,
			wantHeader: http.Header{
				"Vary":                   {"Accept"},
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
				"Vary":                   {"Accept"},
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
			sut := dispatch.ByAccept(tc.handlers...)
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
