package dispatch_test

import (
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/bitwizeshift/go-http-middleware/httpserver/dispatch"
	"github.com/bitwizeshift/go-http-middleware/httpserver/httpservertest"
	"github.com/bitwizeshift/go-http-middleware/httpserver/requestkey"
	"github.com/bitwizeshift/go-http-middleware/httpserver/requestkey/requestkeytest"
)

// response is the status and the body that a handler sends.
type response struct {
	Status int
	Body   string
}

// serve sends a request for /n to handler.
func serve(handler http.Handler, n int) response {
	r := httptest.NewRequest(http.MethodGet, "/"+strconv.Itoa(n), nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	return response{Status: w.Code, Body: w.Body.String()}
}

// serveAll sends count requests to handler in sequence.
func serveAll(handler http.Handler, count int) []response {
	responses := make([]response, count)
	for i := range responses {
		responses[i] = serve(handler, i)
	}
	return responses
}

// serveShares sends count concurrent requests to handler, each with a
// different path. It returns the fraction of the responses that has each body.
func serveShares(handler http.Handler, count int) map[string]float64 {
	responses := make([]response, count)
	var wg sync.WaitGroup
	for i := range responses {
		wg.Go(func() { responses[i] = serve(handler, i) })
	}
	wg.Wait()

	totals := make(map[string]int)
	for _, response := range responses {
		totals[response.Body]++
	}
	shares := make(map[string]float64, len(totals))
	for body, total := range totals {
		shares[body] = float64(total) / float64(count)
	}
	return shares
}

func TestWeight(t *testing.T) {
	t.Parallel()

	// Arrange
	handler := http.HandlerFunc(serveNothing)
	wantHandler := dispatch.WeightedHandler{
		Weight:  3,
		Handler: handler,
	}

	// Act
	sut := dispatch.Weight(3, handler)

	// Assert
	opts := equateFuncs()
	if got, want := sut, wantHandler; !cmp.Equal(got, want, opts) {
		t.Errorf("Weight(...) mismatch (-want +got):\n%s", cmp.Diff(want, got, opts))
	}
}

func TestWeightFunc(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		handler http.HandlerFunc
		want    dispatch.WeightedHandler
	}{
		{
			name:    "Handler",
			handler: serveNothing,
			want: dispatch.WeightedHandler{
				Weight:  3,
				Handler: http.HandlerFunc(serveNothing),
			},
		}, {
			name:    "NilHandler",
			handler: nil,
			want: dispatch.WeightedHandler{
				Weight:  3,
				Handler: nil,
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Act
			sut := dispatch.WeightFunc(3, tc.handler)

			// Assert
			opts := equateFuncs()
			if got, want := sut, tc.want; !cmp.Equal(got, want, opts) {
				t.Errorf("WeightFunc(...) mismatch (-want +got):\n%s", cmp.Diff(want, got, opts))
			}
		})
	}
}

func TestWeighted(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		handlers   []dispatch.WeightedHandler
		wantStatus int
		wantBody   string
	}{
		{
			name: "OneHandler",
			handlers: []dispatch.WeightedHandler{
				dispatch.Weight(1, httpservertest.BodyHandler("next")),
			},
			wantStatus: http.StatusOK,
			wantBody:   "next",
		}, {
			name: "NilHandlerSkipped",
			handlers: []dispatch.WeightedHandler{
				dispatch.Weight(3, nil),
				dispatch.Weight(1, httpservertest.BodyHandler("next")),
			},
			wantStatus: http.StatusOK,
			wantBody:   "next",
		}, {
			name: "ZeroWeightSkipped",
			handlers: []dispatch.WeightedHandler{
				dispatch.Weight(0, httpservertest.BodyHandler("zero")),
				dispatch.Weight(1, httpservertest.BodyHandler("next")),
			},
			wantStatus: http.StatusOK,
			wantBody:   "next",
		}, {
			name: "NegativeWeightSkipped",
			handlers: []dispatch.WeightedHandler{
				dispatch.Weight(-1, httpservertest.BodyHandler("negative")),
				dispatch.Weight(1, httpservertest.BodyHandler("next")),
			},
			wantStatus: http.StatusOK,
			wantBody:   "next",
		}, {
			name: "NoAvailableHandlers",
			handlers: []dispatch.WeightedHandler{
				dispatch.Weight(1, nil),
				dispatch.Weight(0, httpservertest.BodyHandler("zero")),
			},
			wantStatus: http.StatusServiceUnavailable,
			wantBody:   statusBody(http.StatusServiceUnavailable),
		}, {
			name:       "NoHandlers",
			handlers:   nil,
			wantStatus: http.StatusServiceUnavailable,
			wantBody:   statusBody(http.StatusServiceUnavailable),
		}, {
			name: "TotalWeightOverflow",
			handlers: []dispatch.WeightedHandler{
				dispatch.Weight(math.MaxInt64, httpservertest.BodyHandler("a")),
				dispatch.Weight(math.MaxInt64, httpservertest.BodyHandler("b")),
				dispatch.Weight(math.MaxInt64, httpservertest.BodyHandler("c")),
			},
			wantStatus: http.StatusServiceUnavailable,
			wantBody:   statusBody(http.StatusServiceUnavailable),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := dispatch.Weighted(tc.handlers...)
			r := httptest.NewRequest(http.MethodGet, "/", nil)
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

func TestWeighted_ManyRequests_ServesByWeight(t *testing.T) {
	t.Parallel()

	// Arrange
	const requests = 10_000
	handlers := []dispatch.WeightedHandler{
		dispatch.Weight(3, httpservertest.BodyHandler("a")),
		dispatch.Weight(1, httpservertest.BodyHandler("b")),
	}
	sut := dispatch.Weighted(handlers...)
	wantShares := map[string]float64{"a": 0.75, "b": 0.25}

	// Act
	shares := serveShares(sut, requests)

	// Assert
	opts := cmpopts.EquateApprox(0, 0.05)
	if got, want := shares, wantShares; !cmp.Equal(got, want, opts) {
		t.Errorf("ServeHTTP(...) share mismatch (-want +got):\n%s", cmp.Diff(want, got, opts))
	}
}

func TestSticky(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		keyer      requestkey.Keyer
		handlers   []dispatch.WeightedHandler
		wantStatus int
		wantBody   string
	}{
		{
			name:  "KeyOfFirstHandler",
			keyer: requestkeytest.FixedKeyer("alice"),
			handlers: []dispatch.WeightedHandler{
				dispatch.Weight(3, httpservertest.BodyHandler("a")),
				dispatch.Weight(1, httpservertest.BodyHandler("b")),
			},
			wantStatus: http.StatusOK,
			wantBody:   "a",
		}, {
			name:  "KeyOfSecondHandler",
			keyer: requestkeytest.FixedKeyer("grace"),
			handlers: []dispatch.WeightedHandler{
				dispatch.Weight(3, httpservertest.BodyHandler("a")),
				dispatch.Weight(1, httpservertest.BodyHandler("b")),
			},
			wantStatus: http.StatusOK,
			wantBody:   "b",
		}, {
			name:  "KeyOfSecondHandlerScaledWeights",
			keyer: requestkeytest.FixedKeyer("grace"),
			handlers: []dispatch.WeightedHandler{
				dispatch.Weight(300, httpservertest.BodyHandler("a")),
				dispatch.Weight(100, httpservertest.BodyHandler("b")),
			},
			wantStatus: http.StatusOK,
			wantBody:   "b",
		}, {
			name:  "NilHandlerSkipped",
			keyer: requestkeytest.FixedKeyer("alice"),
			handlers: []dispatch.WeightedHandler{
				dispatch.Weight(3, nil),
				dispatch.Weight(1, httpservertest.BodyHandler("next")),
			},
			wantStatus: http.StatusOK,
			wantBody:   "next",
		}, {
			name:  "ZeroWeightSkipped",
			keyer: requestkeytest.FixedKeyer("alice"),
			handlers: []dispatch.WeightedHandler{
				dispatch.Weight(0, httpservertest.BodyHandler("zero")),
				dispatch.Weight(1, httpservertest.BodyHandler("next")),
			},
			wantStatus: http.StatusOK,
			wantBody:   "next",
		}, {
			name:  "NegativeWeightSkipped",
			keyer: requestkeytest.FixedKeyer("alice"),
			handlers: []dispatch.WeightedHandler{
				dispatch.Weight(-1, httpservertest.BodyHandler("negative")),
				dispatch.Weight(1, httpservertest.BodyHandler("next")),
			},
			wantStatus: http.StatusOK,
			wantBody:   "next",
		}, {
			name:  "NoAvailableHandlers",
			keyer: requestkeytest.FixedKeyer("alice"),
			handlers: []dispatch.WeightedHandler{
				dispatch.Weight(1, nil),
				dispatch.Weight(0, httpservertest.BodyHandler("zero")),
			},
			wantStatus: http.StatusServiceUnavailable,
			wantBody:   statusBody(http.StatusServiceUnavailable),
		}, {
			name:       "NoHandlers",
			keyer:      requestkeytest.FixedKeyer("alice"),
			handlers:   nil,
			wantStatus: http.StatusServiceUnavailable,
			wantBody:   statusBody(http.StatusServiceUnavailable),
		}, {
			name:  "TotalWeightOverflow",
			keyer: requestkeytest.FixedKeyer("alice"),
			handlers: []dispatch.WeightedHandler{
				dispatch.Weight(math.MaxInt64, httpservertest.BodyHandler("a")),
				dispatch.Weight(math.MaxInt64, httpservertest.BodyHandler("b")),
				dispatch.Weight(math.MaxInt64, httpservertest.BodyHandler("c")),
			},
			wantStatus: http.StatusServiceUnavailable,
			wantBody:   statusBody(http.StatusServiceUnavailable),
		}, {
			name:  "NilKeyer",
			keyer: nil,
			handlers: []dispatch.WeightedHandler{
				dispatch.Weight(3, httpservertest.BodyHandler("a")),
				dispatch.Weight(1, httpservertest.BodyHandler("b")),
			},
			wantStatus: http.StatusServiceUnavailable,
			wantBody:   statusBody(http.StatusServiceUnavailable),
		}, {
			name:  "KeyerError",
			keyer: requestkeytest.ErrKeyer(errors.New("no key")),
			handlers: []dispatch.WeightedHandler{
				dispatch.Weight(3, httpservertest.BodyHandler("a")),
				dispatch.Weight(1, httpservertest.BodyHandler("b")),
			},
			wantStatus: http.StatusForbidden,
			wantBody:   statusBody(http.StatusForbidden),
		}, {
			name:  "EmptyKey",
			keyer: requestkeytest.FixedKeyer(""),
			handlers: []dispatch.WeightedHandler{
				dispatch.Weight(3, httpservertest.BodyHandler("a")),
				dispatch.Weight(1, httpservertest.BodyHandler("b")),
			},
			wantStatus: http.StatusForbidden,
			wantBody:   statusBody(http.StatusForbidden),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := dispatch.Sticky(tc.keyer, tc.handlers...)
			r := httptest.NewRequest(http.MethodGet, "/", nil)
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

func TestSticky_DistinctKeys_ServesByWeight(t *testing.T) {
	t.Parallel()

	// Arrange
	const requests = 10_000
	handlers := []dispatch.WeightedHandler{
		dispatch.Weight(3, httpservertest.BodyHandler("a")),
		dispatch.Weight(1, httpservertest.BodyHandler("b")),
	}
	sut := dispatch.Sticky(requestkey.URL(), handlers...)
	wantShares := map[string]float64{"a": 0.75, "b": 0.25}

	// Act
	shares := serveShares(sut, requests)

	// Assert
	opts := cmpopts.EquateApprox(0, 0.05)
	if got, want := shares, wantShares; !cmp.Equal(got, want, opts) {
		t.Errorf("ServeHTTP(...) share mismatch (-want +got):\n%s", cmp.Diff(want, got, opts))
	}
}

func TestRoundRobin(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		handlers []http.Handler
		requests int
		want     []response
	}{
		{
			name: "SeveralHandlers",
			handlers: []http.Handler{
				httpservertest.BodyHandler("a"),
				httpservertest.BodyHandler("b"),
			},
			requests: 5,
			want: []response{
				{Status: http.StatusOK, Body: "a"},
				{Status: http.StatusOK, Body: "b"},
				{Status: http.StatusOK, Body: "a"},
				{Status: http.StatusOK, Body: "b"},
				{Status: http.StatusOK, Body: "a"},
			},
		}, {
			name:     "OneHandler",
			handlers: []http.Handler{httpservertest.BodyHandler("a")},
			requests: 2,
			want: []response{
				{Status: http.StatusOK, Body: "a"},
				{Status: http.StatusOK, Body: "a"},
			},
		}, {
			name: "NilHandlerSkipped",
			handlers: []http.Handler{
				httpservertest.BodyHandler("a"),
				nil,
				httpservertest.BodyHandler("b"),
			},
			requests: 3,
			want: []response{
				{Status: http.StatusOK, Body: "a"},
				{Status: http.StatusOK, Body: "b"},
				{Status: http.StatusOK, Body: "a"},
			},
		}, {
			name:     "NoAvailableHandlers",
			handlers: []http.Handler{nil},
			requests: 1,
			want: []response{
				{Status: http.StatusServiceUnavailable, Body: statusBody(http.StatusServiceUnavailable)},
			},
		}, {
			name:     "NoHandlers",
			handlers: nil,
			requests: 1,
			want: []response{
				{Status: http.StatusServiceUnavailable, Body: statusBody(http.StatusServiceUnavailable)},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := dispatch.RoundRobin(tc.handlers...)

			// Act
			responses := serveAll(sut, tc.requests)

			// Assert
			if got, want := responses, tc.want; !cmp.Equal(got, want) {
				t.Errorf("ServeHTTP(...) response mismatch (-want +got):\n%s", cmp.Diff(want, got))
			}
		})
	}
}

func TestRoundRobin_ConcurrentRequests_ServesEqually(t *testing.T) {
	t.Parallel()

	// Arrange
	const requests = 100
	sut := dispatch.RoundRobin(
		httpservertest.BodyHandler("a"),
		httpservertest.BodyHandler("b"),
	)
	wantShares := map[string]float64{"a": 0.5, "b": 0.5}

	// Act
	shares := serveShares(sut, requests)

	// Assert
	if got, want := shares, wantShares; !cmp.Equal(got, want) {
		t.Errorf("ServeHTTP(...) share mismatch (-want +got):\n%s", cmp.Diff(want, got))
	}
}
