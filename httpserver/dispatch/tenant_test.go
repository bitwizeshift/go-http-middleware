package dispatch_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/bitwizeshift/go-http-middleware/httpserver/dispatch"
	"github.com/bitwizeshift/go-http-middleware/httpserver/httpservertest"
)

func tenantHeader(r *http.Request) string {
	return r.Header.Get("X-Tenant")
}

func TestTenant(t *testing.T) {
	t.Parallel()

	// Arrange
	handler := http.HandlerFunc(serveNothing)
	wantHandler := dispatch.TenantHandler[string]{
		Tenant:  "acme",
		Handler: handler,
	}

	// Act
	sut := dispatch.Tenant("acme", handler)

	// Assert
	opts := equateFuncs()
	if got, want := sut, wantHandler; !cmp.Equal(got, want, opts) {
		t.Errorf("Tenant(...) mismatch (-want +got):\n%s", cmp.Diff(want, got, opts))
	}
}

func TestTenantFunc(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		handler http.HandlerFunc
		want    dispatch.TenantHandler[string]
	}{
		{
			name:    "Handler",
			handler: serveNothing,
			want: dispatch.TenantHandler[string]{
				Tenant:  "acme",
				Handler: http.HandlerFunc(serveNothing),
			},
		}, {
			name:    "NilHandler",
			handler: nil,
			want: dispatch.TenantHandler[string]{
				Tenant:  "acme",
				Handler: nil,
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Act
			sut := dispatch.TenantFunc("acme", tc.handler)

			// Assert
			opts := equateFuncs()
			if got, want := sut, tc.want; !cmp.Equal(got, want, opts) {
				t.Errorf("TenantFunc(...) mismatch (-want +got):\n%s", cmp.Diff(want, got, opts))
			}
		})
	}
}

func TestBy(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		selector   func(*http.Request) string
		fallback   http.Handler
		handlers   []dispatch.TenantHandler[string]
		tenant     string
		wantStatus int
		wantBody   string
	}{
		{
			name:     "Match",
			selector: tenantHeader,
			fallback: httpservertest.BodyHandler("fallback"),
			handlers: []dispatch.TenantHandler[string]{
				dispatch.Tenant("acme", httpservertest.BodyHandler("acme")),
				dispatch.Tenant("globex", httpservertest.BodyHandler("globex")),
			},
			tenant:     "globex",
			wantStatus: http.StatusOK,
			wantBody:   "globex",
		}, {
			name:     "UnknownKey",
			selector: tenantHeader,
			fallback: httpservertest.BodyHandler("fallback"),
			handlers: []dispatch.TenantHandler[string]{
				dispatch.Tenant("acme", httpservertest.BodyHandler("acme")),
				dispatch.Tenant("globex", httpservertest.BodyHandler("globex")),
			},
			tenant:     "initech",
			wantStatus: http.StatusOK,
			wantBody:   "fallback",
		}, {
			name:     "UnknownKeyNilFallback",
			selector: tenantHeader,
			fallback: nil,
			handlers: []dispatch.TenantHandler[string]{
				dispatch.Tenant("acme", httpservertest.BodyHandler("acme")),
				dispatch.Tenant("globex", httpservertest.BodyHandler("globex")),
			},
			tenant:     "initech",
			wantStatus: http.StatusNotFound,
			wantBody:   "404 page not found\n",
		}, {
			name:     "NilSelector",
			selector: nil,
			fallback: httpservertest.BodyHandler("fallback"),
			handlers: []dispatch.TenantHandler[string]{
				dispatch.Tenant("acme", httpservertest.BodyHandler("acme")),
				dispatch.Tenant("globex", httpservertest.BodyHandler("globex")),
			},
			tenant:     "acme",
			wantStatus: http.StatusOK,
			wantBody:   "fallback",
		}, {
			name:     "NilSelectorNilFallback",
			selector: nil,
			fallback: nil,
			handlers: []dispatch.TenantHandler[string]{
				dispatch.Tenant("acme", httpservertest.BodyHandler("acme")),
				dispatch.Tenant("globex", httpservertest.BodyHandler("globex")),
			},
			tenant:     "acme",
			wantStatus: http.StatusNotFound,
			wantBody:   "404 page not found\n",
		}, {
			name:     "NilHandler",
			selector: tenantHeader,
			fallback: httpservertest.BodyHandler("fallback"),
			handlers: []dispatch.TenantHandler[string]{
				dispatch.Tenant("acme", nil),
			},
			tenant:     "acme",
			wantStatus: http.StatusOK,
			wantBody:   "fallback",
		}, {
			name:       "NoHandlers",
			selector:   tenantHeader,
			fallback:   httpservertest.BodyHandler("fallback"),
			handlers:   nil,
			tenant:     "acme",
			wantStatus: http.StatusOK,
			wantBody:   "fallback",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := dispatch.By(tc.selector, tc.fallback, tc.handlers...)
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.Header.Set("X-Tenant", tc.tenant)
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
