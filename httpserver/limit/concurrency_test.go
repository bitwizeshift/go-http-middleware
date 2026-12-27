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

// entryTimeout is how long a test waits for the held request to reach the
// blocking handler.
const entryTimeout = 5 * time.Second

// blockingHandler holds each request it receives until the test releases it. It
// occupies a slot, so that the next request finds none.
type blockingHandler struct {
	entered chan struct{}
	release chan struct{}
}

func newBlockingHandler() *blockingHandler {
	return &blockingHandler{
		entered: make(chan struct{}, 1),
		release: make(chan struct{}),
	}
}

func (bh *blockingHandler) ServeHTTP(http.ResponseWriter, *http.Request) {
	bh.entered <- struct{}{}

	<-bh.release
}

var _ http.Handler = (*blockingHandler)(nil)

// hold serves one request through handler in another goroutine, and returns
// once that request occupies a slot.
func (bh *blockingHandler) hold(t *testing.T, handler http.Handler) {
	t.Helper()
	t.Cleanup(func() { close(bh.release) })

	go handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/account", nil))

	select {
	case <-bh.entered:
	case <-time.After(entryTimeout):
		t.Fatal("the held request did not reach the handler")
	}
}

func TestConcurrentRequests(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		count      int
		wantStatus int
		wantBody   string
	}{
		{
			name:       "OneSlot",
			count:      1,
			wantStatus: http.StatusOK,
			wantBody:   "next",
		}, {
			name:       "ManySlots",
			count:      100,
			wantStatus: http.StatusOK,
			wantBody:   "next",
		}, {
			name:       "NoLimit",
			count:      0,
			wantStatus: http.StatusOK,
			wantBody:   "next",
		}, {
			name:       "NegativeLimit",
			count:      -1,
			wantStatus: http.StatusOK,
			wantBody:   "next",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := limit.ConcurrentRequests(tc.count, time.Second).
				Chain(httpservertest.BodyHandler("next"))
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

func TestConcurrentRequests_NoFreeSlot(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name           string
		retryAfter     time.Duration
		wantRetryAfter string
	}{
		{
			name:           "WholeSeconds",
			retryAfter:     2 * time.Second,
			wantRetryAfter: "2",
		}, {
			name:           "TruncatedToWholeSeconds",
			retryAfter:     2500 * time.Millisecond,
			wantRetryAfter: "2",
		}, {
			name:           "BelowOneSecond",
			retryAfter:     500 * time.Millisecond,
			wantRetryAfter: "0",
		}, {
			name:           "Negative",
			retryAfter:     -time.Second,
			wantRetryAfter: "0",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			next := newBlockingHandler()
			sut := limit.ConcurrentRequests(1, tc.retryAfter).Chain(next)
			next.hold(t, sut)
			r := httptest.NewRequest(http.MethodGet, "/account", nil)
			w := httptest.NewRecorder()

			// Act
			sut.ServeHTTP(w, r)

			// Assert
			if got, want := w.Code, http.StatusServiceUnavailable; !cmp.Equal(got, want) {
				t.Fatalf("ServeHTTP(...) = %d, want %d", got, want)
			}
			if got, want := w.Body.String(), http.StatusText(http.StatusServiceUnavailable)+"\n"; !cmp.Equal(got, want) {
				t.Errorf("ServeHTTP(...) = %q, want %q", got, want)
			}

			wantHeader := http.Header{
				"Retry-After":            {tc.wantRetryAfter},
				"Content-Type":           {"text/plain; charset=utf-8"},
				"X-Content-Type-Options": {"nosniff"},
			}
			if got, want := w.Header(), wantHeader; !cmp.Equal(got, want) {
				t.Errorf("ServeHTTP(...) = %v, want %v", got, want)
			}
		})
	}
}

func TestConcurrentRequests_SlotReleased_ForwardsNextRequest(t *testing.T) {
	t.Parallel()

	// Arrange
	sut := limit.ConcurrentRequests(1, time.Second).Chain(httpservertest.BodyHandler("next"))
	sut.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/account", nil))
	r := httptest.NewRequest(http.MethodGet, "/account", nil)
	w := httptest.NewRecorder()

	// Act
	sut.ServeHTTP(w, r)

	// Assert
	if got, want := w.Code, http.StatusOK; !cmp.Equal(got, want) {
		t.Fatalf("ServeHTTP(...) = %d, want %d", got, want)
	}
	if got, want := w.Body.String(), "next"; !cmp.Equal(got, want) {
		t.Errorf("ServeHTTP(...) = %q, want %q", got, want)
	}
}
