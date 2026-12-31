package dispatch_test

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/bitwizeshift/go-http-middleware/httpserver/dispatch"
	"github.com/bitwizeshift/go-http-middleware/httpserver/httpservertest"
)

// statusBody returns the body that [http.Error] writes for the text of status.
func statusBody(status int) string {
	return http.StatusText(status) + "\n"
}

// serveNothing is a handler function that leaves the response untouched.
func serveNothing(http.ResponseWriter, *http.Request) {}

// equateFuncs returns a [cmp.Option] that compares handler functions and
// request predicates by their code pointers.
func equateFuncs() cmp.Option {
	return cmp.Options{
		cmp.Comparer(func(lhs, rhs http.HandlerFunc) bool {
			return reflect.ValueOf(lhs).Pointer() == reflect.ValueOf(rhs).Pointer()
		}),
		cmp.Comparer(func(lhs, rhs func(*http.Request) bool) bool {
			return reflect.ValueOf(lhs).Pointer() == reflect.ValueOf(rhs).Pointer()
		}),
	}
}

func TestByContentType(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		handlers   []dispatch.MediaTypeHandler
		header     http.Header
		wantStatus int
		wantBody   string
	}{
		{
			name: "Match",
			handlers: []dispatch.MediaTypeHandler{
				dispatch.MediaType("application/json", httpservertest.BodyHandler("json")),
				dispatch.MediaType("application/xml", httpservertest.BodyHandler("xml")),
			},
			header:     http.Header{"Content-Type": {"application/xml"}},
			wantStatus: http.StatusOK,
			wantBody:   "xml",
		}, {
			name: "HeaderWithParameter",
			handlers: []dispatch.MediaTypeHandler{
				dispatch.MediaType("application/json", httpservertest.BodyHandler("json")),
				dispatch.MediaType("application/xml", httpservertest.BodyHandler("xml")),
			},
			header:     http.Header{"Content-Type": {"application/xml; charset=utf-8"}},
			wantStatus: http.StatusOK,
			wantBody:   "xml",
		}, {
			name: "HeaderInMixedCase",
			handlers: []dispatch.MediaTypeHandler{
				dispatch.MediaType("application/json", httpservertest.BodyHandler("json")),
				dispatch.MediaType("application/xml", httpservertest.BodyHandler("xml")),
			},
			header:     http.Header{"Content-Type": {"Application/XML"}},
			wantStatus: http.StatusOK,
			wantBody:   "xml",
		}, {
			name: "RegisteredInMixedCaseWithSpaces",
			handlers: []dispatch.MediaTypeHandler{
				dispatch.MediaType(" Application/JSON ", httpservertest.BodyHandler("json")),
			},
			header:     http.Header{"Content-Type": {"application/json"}},
			wantStatus: http.StatusOK,
			wantBody:   "json",
		}, {
			name: "DuplicateRegistration",
			handlers: []dispatch.MediaTypeHandler{
				dispatch.MediaType("application/json", httpservertest.BodyHandler("first")),
				dispatch.MediaType("application/json", httpservertest.BodyHandler("last")),
			},
			header:     http.Header{"Content-Type": {"application/json"}},
			wantStatus: http.StatusOK,
			wantBody:   "last",
		}, {
			name: "NilHandler",
			handlers: []dispatch.MediaTypeHandler{
				dispatch.MediaType("application/json", nil),
			},
			header:     http.Header{"Content-Type": {"application/json"}},
			wantStatus: http.StatusUnsupportedMediaType,
			wantBody:   statusBody(http.StatusUnsupportedMediaType),
		}, {
			name:       "NoHandlers",
			handlers:   nil,
			header:     http.Header{"Content-Type": {"application/json"}},
			wantStatus: http.StatusUnsupportedMediaType,
			wantBody:   statusBody(http.StatusUnsupportedMediaType),
		}, {
			name: "Unsupported",
			handlers: []dispatch.MediaTypeHandler{
				dispatch.MediaType("application/json", httpservertest.BodyHandler("json")),
				dispatch.MediaType("application/xml", httpservertest.BodyHandler("xml")),
			},
			header:     http.Header{"Content-Type": {"text/plain"}},
			wantStatus: http.StatusUnsupportedMediaType,
			wantBody:   statusBody(http.StatusUnsupportedMediaType),
		}, {
			name: "Missing",
			handlers: []dispatch.MediaTypeHandler{
				dispatch.MediaType("application/json", httpservertest.BodyHandler("json")),
				dispatch.MediaType("application/xml", httpservertest.BodyHandler("xml")),
			},
			header:     nil,
			wantStatus: http.StatusUnsupportedMediaType,
			wantBody:   statusBody(http.StatusUnsupportedMediaType),
		}, {
			name: "Repeated",
			handlers: []dispatch.MediaTypeHandler{
				dispatch.MediaType("application/json", httpservertest.BodyHandler("json")),
				dispatch.MediaType("application/xml", httpservertest.BodyHandler("xml")),
			},
			header:     http.Header{"Content-Type": {"application/json", "application/json"}},
			wantStatus: http.StatusUnsupportedMediaType,
			wantBody:   statusBody(http.StatusUnsupportedMediaType),
		}, {
			name: "Empty",
			handlers: []dispatch.MediaTypeHandler{
				dispatch.MediaType("application/json", httpservertest.BodyHandler("json")),
				dispatch.MediaType("application/xml", httpservertest.BodyHandler("xml")),
			},
			header:     http.Header{"Content-Type": {""}},
			wantStatus: http.StatusUnsupportedMediaType,
			wantBody:   statusBody(http.StatusUnsupportedMediaType),
		}, {
			name: "MalformedParameter",
			handlers: []dispatch.MediaTypeHandler{
				dispatch.MediaType("application/json", httpservertest.BodyHandler("json")),
				dispatch.MediaType("application/xml", httpservertest.BodyHandler("xml")),
			},
			header:     http.Header{"Content-Type": {"application/json; charset"}},
			wantStatus: http.StatusUnsupportedMediaType,
			wantBody:   statusBody(http.StatusUnsupportedMediaType),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := dispatch.ByContentType(tc.handlers...)
			r := httptest.NewRequest(http.MethodGet, "/", nil)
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
