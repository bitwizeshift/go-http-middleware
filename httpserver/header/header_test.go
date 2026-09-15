package header_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/bitwizeshift/go-http-middleware/httpserver"
	"github.com/bitwizeshift/go-http-middleware/httpserver/header"
	"github.com/bitwizeshift/go-http-middleware/httpserver/httpservertest"
)

// sniffedType is the Content-Type that [httptest.ResponseRecorder] detects for
// a text body that the handler leaves unnamed.
const sniffedType = "text/plain; charset=utf-8"

// serve chains middlewares onto next, serves one request, and returns the
// recorder that holds the response.
func serve(t *testing.T, next http.Handler, middlewares ...httpserver.Middleware) *httptest.ResponseRecorder {
	t.Helper()
	sut := httpserver.Chain(next, middlewares...)
	w := httptest.NewRecorder()

	sut.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/account", nil))
	return w
}

func TestSet(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		headers http.Header
		next    http.Handler
		want    http.Header
	}{
		{
			name:    "ResponseCarriesNoField",
			headers: http.Header{"Cache-Control": {"no-store"}},
			next:    httpservertest.BodyHandler("next"),
			want: http.Header{
				"Cache-Control": {"no-store"},
				"Content-Type":  {sniffedType},
			},
		}, {
			name:    "HandlerReplacesTheField",
			headers: http.Header{"Cache-Control": {"no-store"}},
			next:    httpservertest.HeaderHandler(http.Header{"Cache-Control": {"max-age=60"}}, "next"),
			want: http.Header{
				"Cache-Control": {"max-age=60"},
				"Content-Type":  {sniffedType},
			},
		}, {
			name:    "FieldNameIsNotCanonical",
			headers: http.Header{"cache-control": {"no-store"}},
			next:    httpservertest.BodyHandler("next"),
			want: http.Header{
				"Cache-Control": {"no-store"},
				"Content-Type":  {sniffedType},
			},
		}, {
			name:    "FieldHoldsTwoValues",
			headers: http.Header{"Vary": {"Origin", "Accept"}},
			next:    httpservertest.BodyHandler("next"),
			want: http.Header{
				"Vary":         {"Origin", "Accept"},
				"Content-Type": {sniffedType},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			middleware := header.Set(tc.headers)

			// Act
			w := serve(t, tc.next, middleware)

			// Assert
			if got, want := w.Header(), tc.want; !cmp.Equal(got, want) {
				t.Errorf("ServeHTTP(...) = %v, want %v", got, want)
			}
		})
	}
}

func TestAdd(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		middlewares []httpserver.Middleware
		want        http.Header
	}{
		{
			name: "ResponseCarriesNoField",
			middlewares: []httpserver.Middleware{
				header.Add(http.Header{"Vary": {"Origin"}}),
			},
			want: http.Header{
				"Vary":         {"Origin"},
				"Content-Type": {sniffedType},
			},
		}, {
			name: "ResponseCarriesTheField",
			middlewares: []httpserver.Middleware{
				header.Set(http.Header{"Vary": {"Origin"}}),
				header.Add(http.Header{"Vary": {"Accept"}}),
			},
			want: http.Header{
				"Vary":         {"Origin", "Accept"},
				"Content-Type": {sniffedType},
			},
		}, {
			name: "TwoMiddlewareAppendInChainOrder",
			middlewares: []httpserver.Middleware{
				header.Add(http.Header{"Vary": {"Origin"}}),
				header.Add(http.Header{"Vary": {"Accept"}}),
			},
			want: http.Header{
				"Vary":         {"Origin", "Accept"},
				"Content-Type": {sniffedType},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			next := httpservertest.BodyHandler("next")

			// Act
			w := serve(t, next, tc.middlewares...)

			// Assert
			if got, want := w.Header(), tc.want; !cmp.Equal(got, want) {
				t.Errorf("ServeHTTP(...) = %v, want %v", got, want)
			}
		})
	}
}

func TestDefault(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		middlewares []httpserver.Middleware
		want        http.Header
	}{
		{
			name: "ResponseCarriesNoField",
			middlewares: []httpserver.Middleware{
				header.Default(http.Header{"Cache-Control": {"no-store"}}),
			},
			want: http.Header{
				"Cache-Control": {"no-store"},
				"Content-Type":  {sniffedType},
			},
		}, {
			name: "ResponseCarriesTheField",
			middlewares: []httpserver.Middleware{
				header.Set(http.Header{"Cache-Control": {"max-age=60"}}),
				header.Default(http.Header{"Cache-Control": {"no-store"}}),
			},
			want: http.Header{
				"Cache-Control": {"max-age=60"},
				"Content-Type":  {sniffedType},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			next := httpservertest.BodyHandler("next")

			// Act
			w := serve(t, next, tc.middlewares...)

			// Assert
			if got, want := w.Header(), tc.want; !cmp.Equal(got, want) {
				t.Errorf("ServeHTTP(...) = %v, want %v", got, want)
			}
		})
	}
}

func TestRemove(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		middlewares []httpserver.Middleware
		next        http.Handler
		want        http.Header
	}{
		{
			name: "EarlierMiddlewareWroteTheField",
			middlewares: []httpserver.Middleware{
				header.Set(http.Header{"Server": {"test"}}),
				header.Remove("Server"),
			},
			next: httpservertest.BodyHandler("next"),
			want: http.Header{
				"Content-Type": {sniffedType},
			},
		}, {
			name: "HandlerWritesTheFieldAgain",
			middlewares: []httpserver.Middleware{
				header.Remove("Server"),
			},
			next: httpservertest.HeaderHandler(http.Header{"Server": {"test"}}, "next"),
			want: http.Header{
				"Server":       {"test"},
				"Content-Type": {sniffedType},
			},
		}, {
			name: "FieldNameIsNotCanonical",
			middlewares: []httpserver.Middleware{
				header.Set(http.Header{"Server": {"test"}}),
				header.Remove("server"),
			},
			next: httpservertest.BodyHandler("next"),
			want: http.Header{
				"Content-Type": {sniffedType},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			next := tc.next

			// Act
			w := serve(t, next, tc.middlewares...)

			// Assert
			if got, want := w.Header(), tc.want; !cmp.Equal(got, want) {
				t.Errorf("ServeHTTP(...) = %v, want %v", got, want)
			}
		})
	}
}

func TestEnforce(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		headers http.Header
		next    http.Handler
		want    http.Header
	}{
		{
			name:    "HandlerWritesTheSameField",
			headers: http.Header{"Cache-Control": {"no-store"}},
			next:    httpservertest.HeaderHandler(http.Header{"Cache-Control": {"max-age=60"}}, "next"),
			want: http.Header{
				"Cache-Control": {"no-store"},
				"Content-Type":  {sniffedType},
			},
		}, {
			name:    "HandlerWritesAnotherField",
			headers: http.Header{"Cache-Control": {"no-store"}},
			next:    httpservertest.HeaderHandler(http.Header{"Etag": {`"abc"`}}, "next"),
			want: http.Header{
				"Cache-Control": {"no-store"},
				"Etag":          {`"abc"`},
				"Content-Type":  {sniffedType},
			},
		}, {
			name:    "HandlerWritesNothing",
			headers: http.Header{"Cache-Control": {"no-store"}},
			next:    httpservertest.NoOpHandler(),
			want: http.Header{
				"Cache-Control": {"no-store"},
			},
		}, {
			name:    "FieldNameIsNotCanonical",
			headers: http.Header{"cache-control": {"no-store"}},
			next:    httpservertest.HeaderHandler(http.Header{"Cache-Control": {"max-age=60"}}, "next"),
			want: http.Header{
				"Cache-Control": {"no-store"},
				"Content-Type":  {sniffedType},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			middleware := header.Enforce(tc.headers)

			// Act
			w := serve(t, tc.next, middleware)

			// Assert
			if got, want := w.Header(), tc.want; !cmp.Equal(got, want) {
				t.Errorf("ServeHTTP(...) = %v, want %v", got, want)
			}
		})
	}
}

func TestRemoveAll(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		names []string
		next  http.Handler
		want  http.Header
	}{
		{
			name:  "HandlerWritesTheField",
			names: []string{"Server"},
			next:  httpservertest.HeaderHandler(http.Header{"Server": {"test"}}, "next"),
			want: http.Header{
				"Content-Type": {sniffedType},
			},
		}, {
			name:  "HandlerWritesAnotherField",
			names: []string{"Server"},
			next:  httpservertest.HeaderHandler(http.Header{"Etag": {`"abc"`}}, "next"),
			want: http.Header{
				"Etag":         {`"abc"`},
				"Content-Type": {sniffedType},
			},
		}, {
			name:  "FieldNameIsNotCanonical",
			names: []string{"server"},
			next:  httpservertest.HeaderHandler(http.Header{"Server": {"test"}}, "next"),
			want: http.Header{
				"Content-Type": {sniffedType},
			},
		}, {
			name:  "HandlerWritesNothing",
			names: []string{"Server"},
			next:  httpservertest.NoOpHandler(),
			want:  http.Header{},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			middleware := header.RemoveAll(tc.names...)

			// Act
			w := serve(t, tc.next, middleware)

			// Assert
			if got, want := w.Header(), tc.want; !cmp.Equal(got, want) {
				t.Errorf("ServeHTTP(...) = %v, want %v", got, want)
			}
		})
	}
}

func TestMerge(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		headers []http.Header
		want    http.Header
	}{
		{
			name:    "NoHeaders",
			headers: nil,
			want:    http.Header{},
		}, {
			name: "OneHeader",
			headers: []http.Header{
				{"Cache-Control": {"no-store"}},
			},
			want: http.Header{"Cache-Control": {"no-store"}},
		}, {
			name: "LaterFieldReplacesEarlierField",
			headers: []http.Header{
				{"Cache-Control": {"no-store"}},
				{"Cache-Control": {"max-age=60"}},
			},
			want: http.Header{"Cache-Control": {"max-age=60"}},
		}, {
			name: "FieldsWithDifferentNames",
			headers: []http.Header{
				{"Cache-Control": {"no-store"}},
				{"X-Frame-Options": {"DENY"}},
			},
			want: http.Header{
				"Cache-Control":   {"no-store"},
				"X-Frame-Options": {"DENY"},
			},
		}, {
			name: "FieldNameIsNotCanonical",
			headers: []http.Header{
				{"cache-control": {"no-store"}},
			},
			want: http.Header{"Cache-Control": {"no-store"}},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			headers := tc.headers

			// Act
			merged := header.Merge(headers...)

			// Assert
			if got, want := merged, tc.want; !cmp.Equal(got, want) {
				t.Errorf("Merge(...) = %v, want %v", got, want)
			}
		})
	}
}

func TestEnforce_HandlerFlushes_ReachesWrappedWriter(t *testing.T) {
	t.Parallel()

	// Arrange
	next := httpservertest.FlushHandler("next")
	middleware := header.Enforce(http.Header{"Cache-Control": {"no-store"}})

	// Act
	w := serve(t, next, middleware)

	// Assert
	if got, want := w.Flushed, true; !cmp.Equal(got, want) {
		t.Fatalf("ServeHTTP(...) flushed = %t, want %t", got, want)
	}
	if got, want := w.Header().Get("Cache-Control"), "no-store"; !cmp.Equal(got, want) {
		t.Errorf("ServeHTTP(...) = %q, want %q", got, want)
	}
}

func TestEnforce_HandlerSendsStatus_WritesFieldsAndKeepsStatus(t *testing.T) {
	t.Parallel()

	// Arrange
	wantHeader := http.Header{"Cache-Control": {"no-store"}}
	next := httpservertest.StatusHandler(http.StatusNoContent)
	middleware := header.Enforce(http.Header{"Cache-Control": {"no-store"}})

	// Act
	w := serve(t, next, middleware)

	// Assert
	if got, want := w.Code, http.StatusNoContent; !cmp.Equal(got, want) {
		t.Fatalf("ServeHTTP(...) = %d, want %d", got, want)
	}
	if got, want := w.Header(), wantHeader; !cmp.Equal(got, want) {
		t.Errorf("ServeHTTP(...) = %v, want %v", got, want)
	}
}

func TestSet_CallerChangesHeaders_MiddlewareHoldsCopy(t *testing.T) {
	t.Parallel()

	// Arrange
	headers := http.Header{"Cache-Control": {"no-store"}}
	middleware := header.Set(headers)
	headers.Set("Cache-Control", "max-age=60")
	next := httpservertest.BodyHandler("next")

	// Act
	w := serve(t, next, middleware)

	// Assert
	if got, want := w.Header().Get("Cache-Control"), "no-store"; !cmp.Equal(got, want) {
		t.Errorf("ServeHTTP(...) = %q, want %q", got, want)
	}
}

func TestEnforce_RouterSharedMiddleware(t *testing.T) {
	t.Parallel()

	// Arrange
	wantHeader := header.Merge(header.Security(), header.NoCache(), http.Header{
		"Content-Type": {sniffedType},
	})
	sut := httpserver.NewRouter(header.Enforce(header.Security()))
	sut.Handle("/account", httpservertest.BodyHandler("next"), header.Enforce(header.NoCache()))
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/account", nil)

	// Act
	sut.ServeHTTP(w, r)

	// Assert
	if got, want := w.Header(), wantHeader; !cmp.Equal(got, want) {
		t.Errorf("ServeHTTP(...) = %v, want %v", got, want)
	}
}
