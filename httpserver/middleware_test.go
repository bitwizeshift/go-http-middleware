package httpserver_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/bitwizeshift/go-http-middleware/httpserver"
	"github.com/bitwizeshift/go-http-middleware/httpserver/httpservertest"
)

// tag returns a [httpserver.Middleware] that writes name and ">" to the
// response, then calls next. The body of a response records the order in which
// the tagged middleware ran.
func tag(name string) httpserver.Middleware {
	return httpserver.MiddlewareFunc(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.WriteString(w, name+">")
			next.ServeHTTP(w, r)
		})
	})
}

func TestMiddlewareFunc_Chain_CallsFunc(t *testing.T) {
	t.Parallel()

	// Arrange
	sut := httpserver.MiddlewareFunc(tag("outer").Chain)
	r := httptest.NewRequest(http.MethodGet, "/account", nil)
	w := httptest.NewRecorder()

	// Act
	handler := sut.Chain(httpservertest.BodyHandler("next"))
	handler.ServeHTTP(w, r)

	// Assert
	if got, want := w.Body.String(), "outer>next"; !cmp.Equal(got, want) {
		t.Errorf("Chain(...) = %q, want %q", got, want)
	}
}

func TestChain(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		middlewares []httpserver.Middleware
		want        string
	}{
		{
			name:        "NoMiddleware",
			middlewares: nil,
			want:        "root",
		}, {
			name:        "OneMiddleware",
			middlewares: []httpserver.Middleware{tag("m1")},
			want:        "m1>root",
		}, {
			name:        "SeveralMiddlewares",
			middlewares: []httpserver.Middleware{tag("m1"), tag("m2"), tag("m3")},
			want:        "m1>m2>m3>root",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			root := httpservertest.BodyHandler("root")
			r := httptest.NewRequest(http.MethodGet, "/account", nil)
			w := httptest.NewRecorder()

			// Act
			sut := httpserver.Chain(root, tc.middlewares...)
			sut.ServeHTTP(w, r)

			// Assert
			if got, want := w.Body.String(), tc.want; !cmp.Equal(got, want) {
				t.Errorf("Chain(...) = %q, want %q", got, want)
			}
		})
	}
}

func TestGroup(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		middlewares []httpserver.Middleware
		want        string
	}{
		{
			name:        "NoMiddleware",
			middlewares: nil,
			want:        "root",
		}, {
			name:        "OneMiddleware",
			middlewares: []httpserver.Middleware{tag("m1")},
			want:        "m1>root",
		}, {
			name:        "SeveralMiddlewares",
			middlewares: []httpserver.Middleware{tag("m1"), tag("m2"), tag("m3")},
			want:        "m1>m2>m3>root",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			root := httpservertest.BodyHandler("root")
			sut := httpserver.Group(tc.middlewares...)
			r := httptest.NewRequest(http.MethodGet, "/account", nil)
			w := httptest.NewRecorder()

			// Act
			handler := httpserver.Chain(root, sut)
			handler.ServeHTTP(w, r)

			// Assert
			if got, want := w.Body.String(), tc.want; !cmp.Equal(got, want) {
				t.Errorf("Group(...) = %q, want %q", got, want)
			}
		})
	}
}

func TestGroup_BetweenMiddlewares_KeepsOrder(t *testing.T) {
	t.Parallel()

	// Arrange
	root := httpservertest.BodyHandler("root")
	sut := httpserver.Group(tag("m2"), tag("m3"))
	r := httptest.NewRequest(http.MethodGet, "/account", nil)
	w := httptest.NewRecorder()

	// Act
	handler := httpserver.Chain(root, tag("m1"), sut, tag("m4"))
	handler.ServeHTTP(w, r)

	// Assert
	if got, want := w.Body.String(), "m1>m2>m3>m4>root"; !cmp.Equal(got, want) {
		t.Errorf("Group(...) = %q, want %q", got, want)
	}
}
