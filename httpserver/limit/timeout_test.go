package limit_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/bitwizeshift/go-http-middleware/httpserver/httpservertest"
	"github.com/bitwizeshift/go-http-middleware/httpserver/limit"
)

// blockHandler is an [net/http.Handler] that writes nothing and returns only
// after the request context ends.
type blockHandler struct{}

func (bh blockHandler) ServeHTTP(_ http.ResponseWriter, r *http.Request) {
	<-r.Context().Done()
}

var _ http.Handler = (*blockHandler)(nil)

func TestTimeout(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		next       http.Handler
		timeout    time.Duration
		msg        string
		wantStatus int
		wantBody   string
	}{
		{
			name:       "HandlerReturnsInTime",
			next:       httpservertest.BodyHandler("next"),
			timeout:    time.Minute,
			msg:        "slow",
			wantStatus: http.StatusOK,
			wantBody:   "next",
		}, {
			name:       "HandlerExceedsTimeout",
			next:       blockHandler{},
			timeout:    time.Millisecond,
			msg:        "slow",
			wantStatus: http.StatusServiceUnavailable,
			wantBody:   "slow",
		}, {
			name:       "HandlerExceedsTimeoutWithEmptyMessage",
			next:       blockHandler{},
			timeout:    time.Millisecond,
			msg:        "",
			wantStatus: http.StatusServiceUnavailable,
			wantBody:   "Request timed out",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := limit.Timeout(tc.timeout, tc.msg).Chain(tc.next)
			r := httptest.NewRequest(http.MethodGet, "/account", nil)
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
