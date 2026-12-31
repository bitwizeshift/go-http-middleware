package dispatch_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/bitwizeshift/go-http-middleware/httpserver/dispatch"
	"github.com/bitwizeshift/go-http-middleware/httpserver/httpservertest"
)

func isGet(r *http.Request) bool {
	return r.Method == http.MethodGet
}

func isPost(r *http.Request) bool {
	return r.Method == http.MethodPost
}

func TestCase(t *testing.T) {
	t.Parallel()

	// Arrange
	handler := http.HandlerFunc(serveNothing)
	wantHandler := dispatch.CaseHandler{
		Predicate: isGet,
		Handler:   handler,
	}

	// Act
	sut := dispatch.Case(isGet, handler)

	// Assert
	opts := equateFuncs()
	if got, want := sut, wantHandler; !cmp.Equal(got, want, opts) {
		t.Errorf("Case(...) mismatch (-want +got):\n%s", cmp.Diff(want, got, opts))
	}
}

func TestCaseFunc(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		handler http.HandlerFunc
		want    dispatch.CaseHandler
	}{
		{
			name:    "Handler",
			handler: serveNothing,
			want: dispatch.CaseHandler{
				Predicate: isGet,
				Handler:   http.HandlerFunc(serveNothing),
			},
		}, {
			name:    "NilHandler",
			handler: nil,
			want: dispatch.CaseHandler{
				Predicate: isGet,
				Handler:   nil,
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Act
			sut := dispatch.CaseFunc(isGet, tc.handler)

			// Assert
			opts := equateFuncs()
			if got, want := sut, tc.want; !cmp.Equal(got, want, opts) {
				t.Errorf("CaseFunc(...) mismatch (-want +got):\n%s", cmp.Diff(want, got, opts))
			}
		})
	}
}

func TestSwitch(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name           string
		defaultHandler http.Handler
		cases          []dispatch.CaseHandler
		wantStatus     int
		wantBody       string
	}{
		{
			name:           "FirstCase",
			defaultHandler: httpservertest.BodyHandler("default"),
			cases: []dispatch.CaseHandler{
				dispatch.Case(isGet, httpservertest.BodyHandler("get")),
				dispatch.Case(isPost, httpservertest.BodyHandler("post")),
			},
			wantStatus: http.StatusOK,
			wantBody:   "get",
		}, {
			name:           "LaterCase",
			defaultHandler: httpservertest.BodyHandler("default"),
			cases: []dispatch.CaseHandler{
				dispatch.Case(isPost, httpservertest.BodyHandler("post")),
				dispatch.Case(isGet, httpservertest.BodyHandler("get")),
			},
			wantStatus: http.StatusOK,
			wantBody:   "get",
		}, {
			name:           "SeveralMatches",
			defaultHandler: httpservertest.BodyHandler("default"),
			cases: []dispatch.CaseHandler{
				dispatch.Case(isGet, httpservertest.BodyHandler("first")),
				dispatch.Case(isGet, httpservertest.BodyHandler("second")),
			},
			wantStatus: http.StatusOK,
			wantBody:   "first",
		}, {
			name:           "NoMatch",
			defaultHandler: httpservertest.BodyHandler("default"),
			cases: []dispatch.CaseHandler{
				dispatch.Case(isPost, httpservertest.BodyHandler("post")),
			},
			wantStatus: http.StatusOK,
			wantBody:   "default",
		}, {
			name:           "NoCases",
			defaultHandler: httpservertest.BodyHandler("default"),
			cases:          nil,
			wantStatus:     http.StatusOK,
			wantBody:       "default",
		}, {
			name:           "NilPredicate",
			defaultHandler: httpservertest.BodyHandler("default"),
			cases: []dispatch.CaseHandler{
				dispatch.Case(nil, httpservertest.BodyHandler("nil")),
				dispatch.Case(isGet, httpservertest.BodyHandler("get")),
			},
			wantStatus: http.StatusOK,
			wantBody:   "get",
		}, {
			name:           "NilCaseHandler",
			defaultHandler: httpservertest.BodyHandler("default"),
			cases: []dispatch.CaseHandler{
				dispatch.Case(isGet, nil),
			},
			wantStatus: http.StatusOK,
			wantBody:   "",
		}, {
			name:           "NilDefaultHandler",
			defaultHandler: nil,
			cases: []dispatch.CaseHandler{
				dispatch.Case(isPost, httpservertest.BodyHandler("post")),
			},
			wantStatus: http.StatusOK,
			wantBody:   "",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := dispatch.Switch(tc.defaultHandler, tc.cases...)
			r := httptest.NewRequest(http.MethodGet, "/", nil)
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

func TestIf(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		predicate  func(*http.Request) bool
		then       http.Handler
		otherwise  http.Handler
		wantStatus int
		wantBody   string
	}{
		{
			name:       "True",
			predicate:  isGet,
			then:       httpservertest.BodyHandler("then"),
			otherwise:  httpservertest.BodyHandler("otherwise"),
			wantStatus: http.StatusOK,
			wantBody:   "then",
		}, {
			name:       "False",
			predicate:  isPost,
			then:       httpservertest.BodyHandler("then"),
			otherwise:  httpservertest.BodyHandler("otherwise"),
			wantStatus: http.StatusOK,
			wantBody:   "otherwise",
		}, {
			name:       "NilPredicate",
			predicate:  nil,
			then:       httpservertest.BodyHandler("then"),
			otherwise:  httpservertest.BodyHandler("otherwise"),
			wantStatus: http.StatusOK,
			wantBody:   "otherwise",
		}, {
			name:       "NilThen",
			predicate:  isGet,
			then:       nil,
			otherwise:  httpservertest.BodyHandler("otherwise"),
			wantStatus: http.StatusOK,
			wantBody:   "",
		}, {
			name:       "NilOtherwise",
			predicate:  isPost,
			then:       httpservertest.BodyHandler("then"),
			otherwise:  nil,
			wantStatus: http.StatusOK,
			wantBody:   "",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := dispatch.If(tc.predicate, tc.then, tc.otherwise)
			r := httptest.NewRequest(http.MethodGet, "/", nil)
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
