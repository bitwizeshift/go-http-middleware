package httpservertest_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/bitwizeshift/go-http-middleware/httpserver/httpservertest"
)

func TestPrependBody_PrependsTextToBody(t *testing.T) {
	t.Parallel()

	// Arrange
	req := httptest.NewRequest(http.MethodGet, "/", strings.NewReader("root"))
	rr := httptest.NewRecorder()

	var handler http.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(w, r.Body)
	})

	middleware := httpservertest.PrependBody("m1>")
	handler = middleware.Chain(handler)

	// Act
	handler.ServeHTTP(rr, req)

	// Assert
	if got, want := rr.Body.String(), "m1>root"; got != want {
		t.Errorf("response body = %q, want %q", got, want)
	}
}
