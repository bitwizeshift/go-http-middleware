package cors_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/bitwizeshift/go-http-middleware/httpserver"
	"github.com/bitwizeshift/go-http-middleware/httpserver/cors"
	"github.com/bitwizeshift/go-http-middleware/httpserver/httpservertest"
)

// sniffedType is the Content-Type that [httptest.ResponseRecorder] detects for
// a text body that the handler leaves unnamed.
const sniffedType = "text/plain; charset=utf-8"

// The header fields that a browser sends.
const (
	headerOrigin        = "Origin"
	headerRequestMethod = "Access-Control-Request-Method"
)

// corsRequest returns a request that carries the fields a browser sends. It
// omits a field whose value is empty.
func corsRequest(method, origin, requestMethod string) *http.Request {
	r := httptest.NewRequest(method, "/account", nil)
	if origin != "" {
		r.Header.Set(headerOrigin, origin)
	}
	if requestMethod != "" {
		r.Header.Set(headerRequestMethod, requestMethod)
	}
	return r
}

func TestAllow(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name          string
		policy        cors.Policy
		method        string
		origin        string
		requestMethod string
		wantStatus    int
		wantBody      string
		wantHeader    http.Header
	}{
		{
			name:       "RequestCarriesNoOrigin",
			policy:     cors.Policy{Origins: cors.AnyOrigin()},
			method:     http.MethodGet,
			wantStatus: http.StatusOK,
			wantBody:   "next",
			wantHeader: http.Header{
				"Vary":         {"Origin"},
				"Content-Type": {sniffedType},
			},
		}, {
			name:       "PolicyRefusesTheOrigin",
			policy:     cors.Policy{Origins: cors.Origins("https://example.com")},
			method:     http.MethodGet,
			origin:     "https://evil.test",
			wantStatus: http.StatusOK,
			wantBody:   "next",
			wantHeader: http.Header{
				"Vary":         {"Origin"},
				"Content-Type": {sniffedType},
			},
		}, {
			name:       "PolicyHoldsNoMatcher",
			policy:     cors.Policy{},
			method:     http.MethodGet,
			origin:     "https://example.com",
			wantStatus: http.StatusOK,
			wantBody:   "next",
			wantHeader: http.Header{
				"Vary":         {"Origin"},
				"Content-Type": {sniffedType},
			},
		}, {
			name:       "PolicyHoldsAnEmptyList",
			policy:     cors.Policy{Origins: cors.Origins()},
			method:     http.MethodGet,
			origin:     "https://example.com",
			wantStatus: http.StatusOK,
			wantBody:   "next",
			wantHeader: http.Header{
				"Vary":         {"Origin"},
				"Content-Type": {sniffedType},
			},
		}, {
			name: "PolicyAdmitsTheOrigin",
			policy: cors.Policy{
				Origins: cors.Origins("https://example.com"),
				Expose:  []string{"X-Request-ID", "ETag"},
			},
			method:     http.MethodGet,
			origin:     "https://example.com",
			wantStatus: http.StatusOK,
			wantBody:   "next",
			wantHeader: http.Header{
				"Vary":                          {"Origin"},
				"Access-Control-Allow-Origin":   {"https://example.com"},
				"Access-Control-Expose-Headers": {"X-Request-ID, ETag"},
				"Content-Type":                  {sniffedType},
			},
		}, {
			name:       "PolicyAdmitsEachOrigin",
			policy:     cors.Policy{Origins: cors.AnyOrigin()},
			method:     http.MethodGet,
			origin:     "https://example.com",
			wantStatus: http.StatusOK,
			wantBody:   "next",
			wantHeader: http.Header{
				"Vary":                        {"Origin"},
				"Access-Control-Allow-Origin": {"*"},
				"Content-Type":                {sniffedType},
			},
		}, {
			name: "PolicyAdmitsEachOriginWithCredentials",
			policy: cors.Policy{
				Origins:     cors.AnyOrigin(),
				Credentials: true,
			},
			method:     http.MethodGet,
			origin:     "https://example.com",
			wantStatus: http.StatusOK,
			wantBody:   "next",
			wantHeader: http.Header{
				"Vary":                             {"Origin"},
				"Access-Control-Allow-Origin":      {"https://example.com"},
				"Access-Control-Allow-Credentials": {"true"},
				"Content-Type":                     {sniffedType},
			},
		}, {
			name:       "OptionsWithoutARequestMethod",
			policy:     cors.Policy{Origins: cors.Origins("https://example.com")},
			method:     http.MethodOptions,
			origin:     "https://example.com",
			wantStatus: http.StatusOK,
			wantBody:   "next",
			wantHeader: http.Header{
				"Vary":                        {"Origin"},
				"Access-Control-Allow-Origin": {"https://example.com"},
				"Content-Type":                {sniffedType},
			},
		}, {
			name: "PreflightFromAnAdmittedOrigin",
			policy: cors.Policy{
				Origins: cors.Origins("https://example.com"),
				Methods: []string{http.MethodGet, http.MethodPost},
				Headers: []string{"Authorization", "Content-Type"},
				MaxAge:  10 * time.Minute,
			},
			method:        http.MethodOptions,
			origin:        "https://example.com",
			requestMethod: http.MethodPost,
			wantStatus:    http.StatusNoContent,
			wantBody:      "",
			wantHeader: http.Header{
				"Vary": {
					"Origin",
					"Access-Control-Request-Method",
					"Access-Control-Request-Headers",
				},
				"Access-Control-Allow-Origin":  {"https://example.com"},
				"Access-Control-Allow-Methods": {"GET, POST"},
				"Access-Control-Allow-Headers": {"Authorization, Content-Type"},
				"Access-Control-Max-Age":       {"600"},
			},
		}, {
			name: "PreflightWithAMaxAgeBelowOneSecond",
			policy: cors.Policy{
				Origins: cors.Origins("https://example.com"),
				Methods: []string{http.MethodGet},
				MaxAge:  500 * time.Millisecond,
			},
			method:        http.MethodOptions,
			origin:        "https://example.com",
			requestMethod: http.MethodGet,
			wantStatus:    http.StatusNoContent,
			wantBody:      "",
			wantHeader: http.Header{
				"Vary": {
					"Origin",
					"Access-Control-Request-Method",
					"Access-Control-Request-Headers",
				},
				"Access-Control-Allow-Origin":  {"https://example.com"},
				"Access-Control-Allow-Methods": {"GET"},
			},
		}, {
			name: "PreflightWithCredentials",
			policy: cors.Policy{
				Origins:     cors.Origins("https://example.com"),
				Methods:     []string{http.MethodGet},
				Credentials: true,
			},
			method:        http.MethodOptions,
			origin:        "https://example.com",
			requestMethod: http.MethodGet,
			wantStatus:    http.StatusNoContent,
			wantBody:      "",
			wantHeader: http.Header{
				"Vary": {
					"Origin",
					"Access-Control-Request-Method",
					"Access-Control-Request-Headers",
				},
				"Access-Control-Allow-Origin":      {"https://example.com"},
				"Access-Control-Allow-Methods":     {"GET"},
				"Access-Control-Allow-Credentials": {"true"},
			},
		}, {
			name:          "PreflightFromARefusedOrigin",
			policy:        cors.Policy{Origins: cors.Origins("https://example.com")},
			method:        http.MethodOptions,
			origin:        "https://evil.test",
			requestMethod: http.MethodPost,
			wantStatus:    http.StatusNoContent,
			wantBody:      "",
			wantHeader: http.Header{
				"Vary": {
					"Origin",
					"Access-Control-Request-Method",
					"Access-Control-Request-Headers",
				},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := cors.Allow(tc.policy).Chain(httpservertest.BodyHandler("next"))
			r := corsRequest(tc.method, tc.origin, tc.requestMethod)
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
			if got, want := w.Header(), tc.wantHeader; !cmp.Equal(got, want) {
				t.Errorf("ServeHTTP(...) = %v, want %v", got, want)
			}
		})
	}
}

func TestAllow_RouterSharedMiddleware(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		origin     string
		wantOrigin string
	}{
		{
			name:       "AdmittedOrigin",
			origin:     "https://example.com",
			wantOrigin: "https://example.com",
		}, {
			name:       "RefusedOrigin",
			origin:     "https://evil.test",
			wantOrigin: "",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			policy := cors.Policy{Origins: cors.Origins("https://example.com")}
			sut := httpserver.NewRouter(cors.Allow(policy))
			sut.Handle("/account", httpservertest.BodyHandler("next"))
			r := corsRequest(http.MethodGet, tc.origin, "")
			w := httptest.NewRecorder()

			// Act
			sut.ServeHTTP(w, r)

			// Assert
			if got, want := w.Code, http.StatusOK; !cmp.Equal(got, want) {
				t.Fatalf("ServeHTTP(...) = %d, want %d", got, want)
			}
			if got, want := w.Header().Get("Access-Control-Allow-Origin"), tc.wantOrigin; !cmp.Equal(got, want) {
				t.Errorf("ServeHTTP(...) = %q, want %q", got, want)
			}
		})
	}
}
