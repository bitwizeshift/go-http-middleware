package recoverytest_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/bitwizeshift/go-http-middleware/httpserver/httpservertest"
	"github.com/bitwizeshift/go-http-middleware/httpserver/recovery"
	"github.com/bitwizeshift/go-http-middleware/httpserver/recovery/recoverytest"
)

func TestNoOpPanicReporter(t *testing.T) {
	t.Parallel()

	// Arrange
	sut := recovery.Recover(recoverytest.NoOpPanicReporter()).
		Chain(httpservertest.PanicHandler("panic value"))
	r := httptest.NewRequest(http.MethodGet, "/account", nil)
	w := httptest.NewRecorder()

	// Act
	sut.ServeHTTP(w, r)

	// Assert
	if got, want := w.Code, http.StatusInternalServerError; !cmp.Equal(got, want) {
		t.Fatalf("ServeHTTP(...) = %d, want %d", got, want)
	}
	if got, want := w.Body.String(), http.StatusText(http.StatusInternalServerError)+"\n"; !cmp.Equal(got, want) {
		t.Errorf("ServeHTTP(...) = %q, want %q", got, want)
	}
}
