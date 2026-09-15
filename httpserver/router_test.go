package httpserver_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/bitwizeshift/go-http-middleware/httpserver"
	"github.com/bitwizeshift/go-http-middleware/httpserver/httpservertest"
)

// notFoundBody is the body that [net/http.ServeMux] writes for a request that
// matches no route.
const notFoundBody = "404 page not found\n"

func TestNewRouter_NoRoutes_RespondsNotFound(t *testing.T) {
	t.Parallel()

	// Arrange
	sut := httpserver.NewRouter()
	r := httptest.NewRequest(http.MethodGet, "/account", nil)
	w := httptest.NewRecorder()

	// Act
	sut.ServeHTTP(w, r)

	// Assert
	if got, want := w.Code, http.StatusNotFound; !cmp.Equal(got, want) {
		t.Fatalf("ServeHTTP(...) = %d, want %d", got, want)
	}
	if got, want := w.Body.String(), notFoundBody; !cmp.Equal(got, want) {
		t.Errorf("ServeHTTP(...) = %q, want %q", got, want)
	}
}

func TestRouter_Handle(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		shared      []httpserver.Middleware
		handler     http.Handler
		middlewares []httpserver.Middleware
		want        string
	}{
		{
			name:        "NoMiddleware",
			shared:      nil,
			handler:     httpservertest.BodyHandler("handler"),
			middlewares: nil,
			want:        "handler",
		}, {
			name: "SharedMiddleware",
			shared: []httpserver.Middleware{
				httpservertest.PrependBody("shared1>"),
				httpservertest.PrependBody("shared2>"),
			},
			handler:     httpservertest.BodyHandler("handler"),
			middlewares: nil,
			want:        "shared1>shared2>handler",
		}, {
			name:    "HandlerMiddleware",
			shared:  nil,
			handler: httpservertest.BodyHandler("handler"),
			middlewares: []httpserver.Middleware{
				httpservertest.PrependBody("route1>"),
				httpservertest.PrependBody("route2>"),
			},
			want: "route1>route2>handler",
		}, {
			name: "SharedAndHandlerMiddleware",
			shared: []httpserver.Middleware{
				httpservertest.PrependBody("shared1>"),
				httpservertest.PrependBody("shared2>"),
			},
			handler: httpservertest.BodyHandler("handler"),
			middlewares: []httpserver.Middleware{
				httpservertest.PrependBody("route1>"),
				httpservertest.PrependBody("route2>"),
			},
			want: "shared1>shared2>route1>route2>handler",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := httpserver.NewRouter(tc.shared...)
			r := httptest.NewRequest(http.MethodGet, "/account", nil)
			w := httptest.NewRecorder()

			// Act
			sut.Handle("/account", tc.handler, tc.middlewares...)
			sut.ServeHTTP(w, r)

			// Assert
			if got, want := w.Body.String(), tc.want; !cmp.Equal(got, want) {
				t.Errorf("Handle(...) = %q, want %q", got, want)
			}
		})
	}
}

func TestRouter_Handler(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		path        string
		wantPattern string
		wantBody    string
	}{
		{
			name:        "RequestMatchesRoute",
			path:        "/account",
			wantPattern: "/account",
			wantBody:    "shared>route>handler",
		}, {
			name:        "RequestMatchesNoRoute",
			path:        "/missing",
			wantPattern: "",
			wantBody:    notFoundBody,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := httpserver.NewRouter(httpservertest.PrependBody("shared>"))
			sut.Handle("/account", httpservertest.BodyHandler("handler"), httpservertest.PrependBody("route>"))
			r := httptest.NewRequest(http.MethodGet, tc.path, nil)
			w := httptest.NewRecorder()

			// Act
			handler, pattern := sut.Handler(r)
			handler.ServeHTTP(w, r)

			// Assert
			if got, want := pattern, tc.wantPattern; !cmp.Equal(got, want) {
				t.Errorf("Handler(...) pattern = %q, want %q", got, want)
			}
			if got, want := w.Body.String(), tc.wantBody; !cmp.Equal(got, want) {
				t.Errorf("Handler(...) = %q, want %q", got, want)
			}
		})
	}
}
