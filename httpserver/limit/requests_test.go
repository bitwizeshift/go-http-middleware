package limit_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/bitwizeshift/go-http-middleware/httpserver/httpservertest"
	"github.com/bitwizeshift/go-http-middleware/httpserver/limit"
	"github.com/bitwizeshift/go-http-middleware/httpserver/limit/rate"
	"github.com/bitwizeshift/go-http-middleware/httpserver/limit/rate/ratetest"
	"github.com/bitwizeshift/go-http-middleware/httpserver/requestkey"
	"github.com/bitwizeshift/go-http-middleware/httpserver/requestkey/requestkeytest"
)

// now is the instant at which the clock of a [synctest] bubble starts.
var now = time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC)

// decisionOf returns a [rate.Decision] with a limit of ten per minute that
// resets at reset.
func decisionOf(allowed bool, remaining int64, reset time.Time) rate.Decision {
	return rate.Decision{
		Allowed:   allowed,
		Limit:     10,
		Remaining: remaining,
		Reset:     reset,
		Window:    time.Minute,
	}
}

// errorRecorder is a [limit.ErrorPolicy] that keeps the last error of each
// method.
type errorRecorder struct {
	key   error
	limit error
}

func (er *errorRecorder) OnKeyError(_ *http.Request, err error) {
	er.key = err
}

func (er *errorRecorder) OnLimitError(_ *http.Request, err error) {
	er.limit = err
}

var _ limit.ErrorPolicy = (*errorRecorder)(nil)

func TestRequests(t *testing.T) {
	t.Parallel()

	testErr := errors.New("test error")
	testCases := []struct {
		name         string
		keyer        requestkey.Keyer
		limiter      rate.Limiter
		headers      rate.Headers
		wantStatus   int
		wantHeader   http.Header
		wantBody     string
		wantKeyErr   error
		wantLimitErr error
	}{
		{
			name:       "Unkeyed",
			keyer:      requestkeytest.ErrKeyer(testErr),
			limiter:    ratetest.FixedLimiter(rate.Decision{}),
			headers:    nil,
			wantStatus: http.StatusForbidden,
			wantHeader: http.Header{
				"Content-Type":           {"text/plain; charset=utf-8"},
				"X-Content-Type-Options": {"nosniff"},
			},
			wantBody:     http.StatusText(http.StatusForbidden) + "\n",
			wantKeyErr:   testErr,
			wantLimitErr: nil,
		},
		{
			name:       "LimiterErr",
			keyer:      requestkeytest.FixedKeyer("key"),
			limiter:    ratetest.ErrLimiter(testErr),
			headers:    nil,
			wantStatus: http.StatusOK,
			wantHeader: http.Header{
				"Content-Type": {"text/plain; charset=utf-8"},
			},
			wantBody:     "ok",
			wantKeyErr:   nil,
			wantLimitErr: testErr,
		},
		{
			name:       "Refused",
			keyer:      requestkeytest.FixedKeyer("key"),
			limiter:    ratetest.FixedLimiter(decisionOf(false, 0, now.Add(30*time.Second))),
			headers:    nil,
			wantStatus: http.StatusTooManyRequests,
			wantHeader: http.Header{
				"Content-Type":           {"text/plain; charset=utf-8"},
				"X-Content-Type-Options": {"nosniff"},
				"X-Ratelimit-Limit":      {"10"},
				"X-Ratelimit-Remaining":  {"0"},
				"X-Ratelimit-Reset":      {"946684830"},
				"Retry-After":            {"30"},
			},
			wantBody:     http.StatusText(http.StatusTooManyRequests) + "\n",
			wantKeyErr:   nil,
			wantLimitErr: nil,
		},
		{
			name:       "Allowed",
			keyer:      requestkeytest.FixedKeyer("key"),
			limiter:    ratetest.FixedLimiter(decisionOf(true, 7, now.Add(30*time.Second))),
			headers:    nil,
			wantStatus: http.StatusOK,
			wantHeader: http.Header{
				"Content-Type":          {"text/plain; charset=utf-8"},
				"X-Ratelimit-Limit":     {"10"},
				"X-Ratelimit-Remaining": {"7"},
				"X-Ratelimit-Reset":     {"946684830"},
			},
			wantBody:     "ok",
			wantKeyErr:   nil,
			wantLimitErr: nil,
		},
		{
			name:       "ResetRoundsUp",
			keyer:      requestkeytest.FixedKeyer("key"),
			limiter:    ratetest.FixedLimiter(decisionOf(false, 0, now.Add(1500*time.Millisecond))),
			headers:    nil,
			wantStatus: http.StatusTooManyRequests,
			wantHeader: http.Header{
				"Content-Type":           {"text/plain; charset=utf-8"},
				"X-Content-Type-Options": {"nosniff"},
				"X-Ratelimit-Limit":      {"10"},
				"X-Ratelimit-Remaining":  {"0"},
				"X-Ratelimit-Reset":      {"946684802"},
				"Retry-After":            {"2"},
			},
			wantBody:     http.StatusText(http.StatusTooManyRequests) + "\n",
			wantKeyErr:   nil,
			wantLimitErr: nil,
		},
		{
			name:       "ResetPassed",
			keyer:      requestkeytest.FixedKeyer("key"),
			limiter:    ratetest.FixedLimiter(decisionOf(true, 10, now.Add(-10*time.Second))),
			headers:    nil,
			wantStatus: http.StatusOK,
			wantHeader: http.Header{
				"Content-Type":          {"text/plain; charset=utf-8"},
				"X-Ratelimit-Limit":     {"10"},
				"X-Ratelimit-Remaining": {"10"},
				"X-Ratelimit-Reset":     {"946684790"},
			},
			wantBody:     "ok",
			wantKeyErr:   nil,
			wantLimitErr: nil,
		},
		{
			name:  "LimiterClock",
			keyer: requestkeytest.FixedKeyer("key"),
			limiter: ratetest.FixedLimiter(rate.Decision{
				Allowed:   false,
				Limit:     10,
				Remaining: 0,
				Reset:     now.Add(130 * time.Second),
				Now:       now.Add(100 * time.Second),
				Window:    time.Minute,
			}),
			headers:    nil,
			wantStatus: http.StatusTooManyRequests,
			wantHeader: http.Header{
				"Content-Type":           {"text/plain; charset=utf-8"},
				"X-Content-Type-Options": {"nosniff"},
				"X-Ratelimit-Limit":      {"10"},
				"X-Ratelimit-Remaining":  {"0"},
				"X-Ratelimit-Reset":      {"946684930"},
				"Retry-After":            {"30"},
			},
			wantBody:     http.StatusText(http.StatusTooManyRequests) + "\n",
			wantKeyErr:   nil,
			wantLimitErr: nil,
		},
		{
			name:       "CustomHeaders",
			keyer:      requestkeytest.FixedKeyer("key"),
			limiter:    ratetest.FixedLimiter(decisionOf(true, 9, now.Add(30*time.Second))),
			headers:    ratetest.FixedHeaderWriter(http.Header{"X-Test": {"present"}}),
			wantStatus: http.StatusOK,
			wantHeader: http.Header{
				"Content-Type": {"text/plain; charset=utf-8"},
				"X-Test":       {"present"},
			},
			wantBody:     "ok",
			wantKeyErr:   nil,
			wantLimitErr: nil,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				// Arrange
				policy := &errorRecorder{}
				sut := &limit.Requests{
					Keyer:       tc.keyer,
					Limiter:     tc.limiter,
					Headers:     tc.headers,
					ErrorPolicy: policy,
				}
				handler := sut.Chain(httpservertest.BodyHandler("ok"))
				r := httptest.NewRequest(http.MethodGet, "/", nil)
				rec := httptest.NewRecorder()

				// Act
				handler.ServeHTTP(rec, r)

				// Assert
				if got, want := policy.key, tc.wantKeyErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
					t.Fatalf("ErrorPolicy.OnKeyError(...) = %v, want %v", got, want)
				}
				if got, want := policy.limit, tc.wantLimitErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
					t.Fatalf("ErrorPolicy.OnLimitError(...) = %v, want %v", got, want)
				}
				if got, want := rec.Code, tc.wantStatus; !cmp.Equal(got, want) {
					t.Errorf("Requests.Chain(...) status = %d, want %d", got, want)
				}
				if got, want := rec.Header(), tc.wantHeader; !cmp.Equal(got, want) {
					t.Errorf("Requests.Chain(...) header (-want +got):\n%s", cmp.Diff(want, got))
				}
				if got, want := rec.Body.String(), tc.wantBody; !cmp.Equal(got, want) {
					t.Errorf("Requests.Chain(...) body = %q, want %q", got, want)
				}
			})
		})
	}
}

func TestRequests_WithNilErrorPolicy(t *testing.T) {
	t.Parallel()

	testErr := errors.New("test error")
	testCases := []struct {
		name       string
		keyer      requestkey.Keyer
		limiter    rate.Limiter
		wantStatus int
		wantBody   string
	}{
		{
			name:       "KeyErr",
			keyer:      requestkeytest.ErrKeyer(testErr),
			limiter:    ratetest.FixedLimiter(rate.Decision{}),
			wantStatus: http.StatusForbidden,
			wantBody:   http.StatusText(http.StatusForbidden) + "\n",
		},
		{
			name:       "LimiterErr",
			keyer:      requestkeytest.FixedKeyer("key"),
			limiter:    ratetest.ErrLimiter(testErr),
			wantStatus: http.StatusOK,
			wantBody:   "ok",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := &limit.Requests{
				Keyer:       tc.keyer,
				Limiter:     tc.limiter,
				ErrorPolicy: nil,
			}
			handler := sut.Chain(httpservertest.BodyHandler("ok"))
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			rec := httptest.NewRecorder()

			// Act
			handler.ServeHTTP(rec, r)

			// Assert
			if got, want := rec.Code, tc.wantStatus; !cmp.Equal(got, want) {
				t.Errorf("Requests.Chain(...) status = %d, want %d", got, want)
			}
			if got, want := rec.Body.String(), tc.wantBody; !cmp.Equal(got, want) {
				t.Errorf("Requests.Chain(...) body = %q, want %q", got, want)
			}
		})
	}
}
