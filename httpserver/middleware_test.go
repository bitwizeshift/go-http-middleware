package httpserver_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/bitwizeshift/go-http-middleware/httpserver"
	"github.com/bitwizeshift/go-http-middleware/httpserver/httpservertest"
)

func TestMiddlewareFunc_Chain_CallsFunc(t *testing.T) {
	t.Parallel()

	// Arrange
	sut := httpserver.MiddlewareFunc(httpservertest.PrependBody("outer>").Chain)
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
			name: "OneMiddleware",
			middlewares: []httpserver.Middleware{
				httpservertest.PrependBody("m1>"),
			},
			want: "m1>root",
		}, {
			name: "SeveralMiddlewares",
			middlewares: []httpserver.Middleware{
				httpservertest.PrependBody("m1>"),
				httpservertest.PrependBody("m2>"),
				httpservertest.PrependBody("m3>"),
			},
			want: "m1>m2>m3>root",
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
			name: "OneMiddleware",
			middlewares: []httpserver.Middleware{
				httpservertest.PrependBody("m1>"),
			},
			want: "m1>root",
		}, {
			name: "SeveralMiddlewares",
			middlewares: []httpserver.Middleware{
				httpservertest.PrependBody("m1>"),
				httpservertest.PrependBody("m2>"),
				httpservertest.PrependBody("m3>"),
			},
			want: "m1>m2>m3>root",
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
	sut := httpserver.Group(
		httpservertest.PrependBody("m2>"),
		httpservertest.PrependBody("m3>"),
	)
	r := httptest.NewRequest(http.MethodGet, "/account", nil)
	w := httptest.NewRecorder()

	// Act
	handler := httpserver.Chain(root,
		httpservertest.PrependBody("m1>"),
		sut,
		httpservertest.PrependBody("m4>"),
	)
	handler.ServeHTTP(w, r)

	// Assert
	if got, want := w.Body.String(), "m1>m2>m3>m4>root"; !cmp.Equal(got, want) {
		t.Errorf("Group(...) = %q, want %q", got, want)
	}
}
