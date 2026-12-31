package dispatch_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/bitwizeshift/go-http-middleware/httpserver/dispatch"
	"github.com/bitwizeshift/go-http-middleware/httpserver/httpservertest"
)

func TestHost(t *testing.T) {
	t.Parallel()

	// Arrange
	handler := http.HandlerFunc(serveNothing)
	wantHandler := dispatch.HostHandler{
		Host:    "example.com",
		Handler: handler,
	}

	// Act
	sut := dispatch.Host("example.com", handler)

	// Assert
	opts := equateFuncs()
	if got, want := sut, wantHandler; !cmp.Equal(got, want, opts) {
		t.Errorf("Host(...) mismatch (-want +got):\n%s", cmp.Diff(want, got, opts))
	}
}

func TestHostFunc(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		handler http.HandlerFunc
		want    dispatch.HostHandler
	}{
		{
			name:    "Handler",
			handler: serveNothing,
			want: dispatch.HostHandler{
				Host:    "example.com",
				Handler: http.HandlerFunc(serveNothing),
			},
		}, {
			name:    "NilHandler",
			handler: nil,
			want: dispatch.HostHandler{
				Host:    "example.com",
				Handler: nil,
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Act
			sut := dispatch.HostFunc("example.com", tc.handler)

			// Assert
			opts := equateFuncs()
			if got, want := sut, tc.want; !cmp.Equal(got, want, opts) {
				t.Errorf("HostFunc(...) mismatch (-want +got):\n%s", cmp.Diff(want, got, opts))
			}
		})
	}
}

func TestByHost(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		handlers   []dispatch.HostHandler
		host       string
		wantStatus int
		wantBody   string
	}{
		{
			name: "Match",
			handlers: []dispatch.HostHandler{
				dispatch.Host("example.com", httpservertest.BodyHandler("root")),
				dispatch.Host("api.example.com", httpservertest.BodyHandler("api")),
			},
			host:       "api.example.com",
			wantStatus: http.StatusOK,
			wantBody:   "api",
		}, {
			name: "RequestInMixedCase",
			handlers: []dispatch.HostHandler{
				dispatch.Host("example.com", httpservertest.BodyHandler("root")),
			},
			host:       "Example.COM",
			wantStatus: http.StatusOK,
			wantBody:   "root",
		}, {
			name: "RegisteredInMixedCase",
			handlers: []dispatch.HostHandler{
				dispatch.Host("Example.COM", httpservertest.BodyHandler("root")),
			},
			host:       "example.com",
			wantStatus: http.StatusOK,
			wantBody:   "root",
		}, {
			name: "RequestTrailingDot",
			handlers: []dispatch.HostHandler{
				dispatch.Host("example.com", httpservertest.BodyHandler("root")),
			},
			host:       "example.com.",
			wantStatus: http.StatusOK,
			wantBody:   "root",
		}, {
			name: "RequestTrailingDotWithPort",
			handlers: []dispatch.HostHandler{
				dispatch.Host("example.com:8080", httpservertest.BodyHandler("port")),
			},
			host:       "example.com.:8080",
			wantStatus: http.StatusOK,
			wantBody:   "port",
		}, {
			name: "RegisteredTrailingDot",
			handlers: []dispatch.HostHandler{
				dispatch.Host("example.com.", httpservertest.BodyHandler("root")),
			},
			host:       "example.com",
			wantStatus: http.StatusOK,
			wantBody:   "root",
		}, {
			name: "PortBeforeHost",
			handlers: []dispatch.HostHandler{
				dispatch.Host("example.com", httpservertest.BodyHandler("root")),
				dispatch.Host("example.com:8080", httpservertest.BodyHandler("port")),
			},
			host:       "example.com:8080",
			wantStatus: http.StatusOK,
			wantBody:   "port",
		}, {
			name: "PortFallsBackToHost",
			handlers: []dispatch.HostHandler{
				dispatch.Host("example.com", httpservertest.BodyHandler("root")),
				dispatch.Host("example.com:8080", httpservertest.BodyHandler("port")),
			},
			host:       "example.com:9090",
			wantStatus: http.StatusOK,
			wantBody:   "root",
		}, {
			name: "PortMismatch",
			handlers: []dispatch.HostHandler{
				dispatch.Host("example.com:8080", httpservertest.BodyHandler("port")),
			},
			host:       "example.com:9090",
			wantStatus: http.StatusNotFound,
			wantBody:   "404 page not found\n",
		}, {
			name: "RequestWithoutRegisteredPort",
			handlers: []dispatch.HostHandler{
				dispatch.Host("example.com:8080", httpservertest.BodyHandler("port")),
			},
			host:       "example.com",
			wantStatus: http.StatusNotFound,
			wantBody:   "404 page not found\n",
		}, {
			name: "IPv6",
			handlers: []dispatch.HostHandler{
				dispatch.Host("[::1]", httpservertest.BodyHandler("local")),
			},
			host:       "[::1]",
			wantStatus: http.StatusOK,
			wantBody:   "local",
		}, {
			name: "IPv6RegisteredWithoutBrackets",
			handlers: []dispatch.HostHandler{
				dispatch.Host("::1", httpservertest.BodyHandler("local")),
			},
			host:       "[::1]",
			wantStatus: http.StatusOK,
			wantBody:   "local",
		}, {
			name: "IPv6Port",
			handlers: []dispatch.HostHandler{
				dispatch.Host("[::1]", httpservertest.BodyHandler("local")),
				dispatch.Host("[::1]:8080", httpservertest.BodyHandler("port")),
			},
			host:       "[::1]:8080",
			wantStatus: http.StatusOK,
			wantBody:   "port",
		}, {
			name: "IPv6PortFallsBackToHost",
			handlers: []dispatch.HostHandler{
				dispatch.Host("[::1]", httpservertest.BodyHandler("local")),
			},
			host:       "[::1]:8080",
			wantStatus: http.StatusOK,
			wantBody:   "local",
		}, {
			name: "DuplicateRegistration",
			handlers: []dispatch.HostHandler{
				dispatch.Host("example.com", httpservertest.BodyHandler("first")),
				dispatch.Host("example.com", httpservertest.BodyHandler("last")),
			},
			host:       "example.com",
			wantStatus: http.StatusOK,
			wantBody:   "last",
		}, {
			name: "UnknownHost",
			handlers: []dispatch.HostHandler{
				dispatch.Host("example.com", httpservertest.BodyHandler("root")),
			},
			host:       "example.org",
			wantStatus: http.StatusNotFound,
			wantBody:   "404 page not found\n",
		}, {
			name: "NilHandler",
			handlers: []dispatch.HostHandler{
				dispatch.Host("example.com", nil),
			},
			host:       "example.com",
			wantStatus: http.StatusNotFound,
			wantBody:   "404 page not found\n",
		}, {
			name:       "NoHandlers",
			handlers:   nil,
			host:       "example.com",
			wantStatus: http.StatusNotFound,
			wantBody:   "404 page not found\n",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := dispatch.ByHost(tc.handlers...)
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.Host = tc.host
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
