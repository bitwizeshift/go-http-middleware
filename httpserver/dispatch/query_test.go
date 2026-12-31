package dispatch_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/bitwizeshift/go-http-middleware/httpserver/dispatch"
	"github.com/bitwizeshift/go-http-middleware/httpserver/httpservertest"
)

func TestQueryValue(t *testing.T) {
	t.Parallel()

	// Arrange
	handler := http.HandlerFunc(serveNothing)
	wantHandler := dispatch.QueryValueHandler{
		Value:   "v1",
		Handler: handler,
	}

	// Act
	sut := dispatch.QueryValue("v1", handler)

	// Assert
	opts := equateFuncs()
	if got, want := sut, wantHandler; !cmp.Equal(got, want, opts) {
		t.Errorf("QueryValue(...) mismatch (-want +got):\n%s", cmp.Diff(want, got, opts))
	}
}

func TestQueryValueFunc(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		handler http.HandlerFunc
		want    dispatch.QueryValueHandler
	}{
		{
			name:    "Handler",
			handler: serveNothing,
			want: dispatch.QueryValueHandler{
				Value:   "v1",
				Handler: http.HandlerFunc(serveNothing),
			},
		}, {
			name:    "NilHandler",
			handler: nil,
			want: dispatch.QueryValueHandler{
				Value:   "v1",
				Handler: nil,
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Act
			sut := dispatch.QueryValueFunc("v1", tc.handler)

			// Assert
			opts := equateFuncs()
			if got, want := sut, tc.want; !cmp.Equal(got, want, opts) {
				t.Errorf("QueryValueFunc(...) mismatch (-want +got):\n%s", cmp.Diff(want, got, opts))
			}
		})
	}
}

func TestByQuery(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		handlers   []dispatch.QueryValueHandler
		target     string
		wantStatus int
		wantBody   string
	}{
		{
			name: "Match",
			handlers: []dispatch.QueryValueHandler{
				dispatch.QueryValue("v1", httpservertest.BodyHandler("one")),
				dispatch.QueryValue("v2", httpservertest.BodyHandler("two")),
			},
			target:     "/?version=v2",
			wantStatus: http.StatusOK,
			wantBody:   "two",
		}, {
			name: "OtherParameters",
			handlers: []dispatch.QueryValueHandler{
				dispatch.QueryValue("v1", httpservertest.BodyHandler("one")),
				dispatch.QueryValue("v2", httpservertest.BodyHandler("two")),
			},
			target:     "/?page=1&version=v2&page=2",
			wantStatus: http.StatusOK,
			wantBody:   "two",
		}, {
			name: "EncodedNameAndValue",
			handlers: []dispatch.QueryValueHandler{
				dispatch.QueryValue("a b&c", httpservertest.BodyHandler("next")),
			},
			target:     "/?%76ersion=a+b%26c",
			wantStatus: http.StatusOK,
			wantBody:   "next",
		}, {
			name: "EmptyValue",
			handlers: []dispatch.QueryValueHandler{
				dispatch.QueryValue("", httpservertest.BodyHandler("next")),
			},
			target:     "/?version=",
			wantStatus: http.StatusOK,
			wantBody:   "next",
		}, {
			name: "NameWithoutValue",
			handlers: []dispatch.QueryValueHandler{
				dispatch.QueryValue("", httpservertest.BodyHandler("next")),
			},
			target:     "/?version",
			wantStatus: http.StatusOK,
			wantBody:   "next",
		}, {
			name: "DuplicateRegistration",
			handlers: []dispatch.QueryValueHandler{
				dispatch.QueryValue("v1", httpservertest.BodyHandler("first")),
				dispatch.QueryValue("v1", httpservertest.BodyHandler("last")),
			},
			target:     "/?version=v1",
			wantStatus: http.StatusOK,
			wantBody:   "last",
		}, {
			name: "NilHandlerSkipped",
			handlers: []dispatch.QueryValueHandler{
				dispatch.QueryValue("v1", nil),
				dispatch.QueryValue("v2", httpservertest.BodyHandler("two")),
			},
			target:     "/?version=v2",
			wantStatus: http.StatusOK,
			wantBody:   "two",
		}, {
			name: "UnknownValue",
			handlers: []dispatch.QueryValueHandler{
				dispatch.QueryValue("v1", httpservertest.BodyHandler("one")),
				dispatch.QueryValue("v2", httpservertest.BodyHandler("two")),
			},
			target:     "/?version=v3",
			wantStatus: http.StatusNotFound,
			wantBody:   "404 page not found\n",
		}, {
			name: "ValueInDifferentCase",
			handlers: []dispatch.QueryValueHandler{
				dispatch.QueryValue("v1", httpservertest.BodyHandler("one")),
				dispatch.QueryValue("v2", httpservertest.BodyHandler("two")),
			},
			target:     "/?version=V1",
			wantStatus: http.StatusNotFound,
			wantBody:   "404 page not found\n",
		}, {
			name: "NameInDifferentCase",
			handlers: []dispatch.QueryValueHandler{
				dispatch.QueryValue("v1", httpservertest.BodyHandler("one")),
				dispatch.QueryValue("v2", httpservertest.BodyHandler("two")),
			},
			target:     "/?Version=v1",
			wantStatus: http.StatusNotFound,
			wantBody:   "404 page not found\n",
		}, {
			name: "Missing",
			handlers: []dispatch.QueryValueHandler{
				dispatch.QueryValue("v1", httpservertest.BodyHandler("one")),
				dispatch.QueryValue("v2", httpservertest.BodyHandler("two")),
			},
			target:     "/",
			wantStatus: http.StatusNotFound,
			wantBody:   "404 page not found\n",
		}, {
			name: "MissingWithEmptyValueRegistered",
			handlers: []dispatch.QueryValueHandler{
				dispatch.QueryValue("", httpservertest.BodyHandler("next")),
			},
			target:     "/",
			wantStatus: http.StatusNotFound,
			wantBody:   "404 page not found\n",
		}, {
			name: "NilHandler",
			handlers: []dispatch.QueryValueHandler{
				dispatch.QueryValue("v1", nil),
				dispatch.QueryValue("v2", httpservertest.BodyHandler("two")),
			},
			target:     "/?version=v1",
			wantStatus: http.StatusNotFound,
			wantBody:   "404 page not found\n",
		}, {
			name: "Repeated",
			handlers: []dispatch.QueryValueHandler{
				dispatch.QueryValue("v1", httpservertest.BodyHandler("one")),
				dispatch.QueryValue("v2", httpservertest.BodyHandler("two")),
			},
			target:     "/?version=v1&version=v2",
			wantStatus: http.StatusBadRequest,
			wantBody:   statusBody(http.StatusBadRequest),
		}, {
			name: "RepeatedSameValue",
			handlers: []dispatch.QueryValueHandler{
				dispatch.QueryValue("v1", httpservertest.BodyHandler("one")),
				dispatch.QueryValue("v2", httpservertest.BodyHandler("two")),
			},
			target:     "/?version=v1&version=v1",
			wantStatus: http.StatusBadRequest,
			wantBody:   statusBody(http.StatusBadRequest),
		}, {
			name: "MalformedValue",
			handlers: []dispatch.QueryValueHandler{
				dispatch.QueryValue("v1", httpservertest.BodyHandler("one")),
				dispatch.QueryValue("v2", httpservertest.BodyHandler("two")),
			},
			target:     "/?version=%zz",
			wantStatus: http.StatusBadRequest,
			wantBody:   statusBody(http.StatusBadRequest),
		}, {
			name: "MalformedOtherParameter",
			handlers: []dispatch.QueryValueHandler{
				dispatch.QueryValue("v1", httpservertest.BodyHandler("one")),
				dispatch.QueryValue("v2", httpservertest.BodyHandler("two")),
			},
			target:     "/?version=v1&page=%zz",
			wantStatus: http.StatusBadRequest,
			wantBody:   statusBody(http.StatusBadRequest),
		}, {
			name: "Semicolon",
			handlers: []dispatch.QueryValueHandler{
				dispatch.QueryValue("v1", httpservertest.BodyHandler("one")),
				dispatch.QueryValue("v2", httpservertest.BodyHandler("two")),
			},
			target:     "/?version=v1;page=1",
			wantStatus: http.StatusBadRequest,
			wantBody:   statusBody(http.StatusBadRequest),
		}, {
			name: "NoAvailableHandlers",
			handlers: []dispatch.QueryValueHandler{
				dispatch.QueryValue("v1", nil),
			},
			target:     "/?version=v1",
			wantStatus: http.StatusInternalServerError,
			wantBody:   statusBody(http.StatusInternalServerError),
		}, {
			name:       "NoHandlers",
			handlers:   nil,
			target:     "/?version=v1",
			wantStatus: http.StatusInternalServerError,
			wantBody:   statusBody(http.StatusInternalServerError),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := dispatch.ByQuery("version", tc.handlers...)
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
