package logging_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/bitwizeshift/go-http-middleware/httpserver/httpservertest"
	"github.com/bitwizeshift/go-http-middleware/httpserver/telemetry/logging"
	"github.com/bitwizeshift/go-http-middleware/httpserver/telemetry/logging/loggingtest"
)

func response(status int) *http.Response {
	return &http.Response{
		Status:     http.StatusText(status),
		StatusCode: status,
	}
}

// bodyResponse returns the response that [logging.LogResponse] reports for
// a handler that sends status with a body of length bytes.
func bodyResponse(status int, length int64) *http.Response {
	resp := response(status)
	resp.ContentLength = length
	return resp
}

// headerResponse returns the response that [logging.LogResponse] reports
// for a handler that sends header with a body of length bytes.
func headerResponse(header http.Header, length int64) *http.Response {
	resp := bodyResponse(http.StatusOK, length)
	resp.Header = header
	return resp
}

func TestSlogResponseLogger_LogResponse(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		target string
		status int
		want   map[string]any
	}{
		{
			name:   "Success",
			target: "/account",
			status: http.StatusOK,
			want: map[string]any{
				"level":       "INFO",
				"msg":         "GET /account",
				"host":        "example.com",
				"status":      "OK",
				"status_code": float64(http.StatusOK),
				"latency":     float64(time.Second),
			},
		}, {
			name:   "ClientError",
			target: "/account?page=2",
			status: http.StatusNotFound,
			want: map[string]any{
				"level":       "WARN",
				"msg":         "GET /account?page=2",
				"host":        "example.com",
				"query":       map[string]any{"page": "2"},
				"status":      "Not Found",
				"status_code": float64(http.StatusNotFound),
				"latency":     float64(time.Second),
			},
		}, {
			name:   "ServerError",
			target: "/account",
			status: http.StatusInternalServerError,
			want: map[string]any{
				"level":       "ERROR",
				"msg":         "GET /account",
				"host":        "example.com",
				"status":      "Internal Server Error",
				"status_code": float64(http.StatusInternalServerError),
				"latency":     float64(time.Second),
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			buf := &bytes.Buffer{}
			sut := &logging.SlogResponseLogger{Logger: jsonLogger(buf)}
			r := httptest.NewRequest(http.MethodGet, tc.target, nil)
			resp := response(tc.status)

			// Act
			sut.LogResponse(time.Second, r, resp)

			// Assert
			fields := entry(t, buf)
			if got, want := fields, tc.want; !cmp.Equal(got, want) {
				t.Errorf("LogResponse(...) (-want +got):\n%s", cmp.Diff(want, got))
			}
		})
	}
}

func TestLogResponse(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		next         http.Handler
		wantStatus   int
		wantBody     string
		wantFlushed  bool
		wantResponse *http.Response
	}{
		{
			name:         "HandlerWritesBody",
			next:         httpservertest.BodyHandler("next"),
			wantStatus:   http.StatusOK,
			wantBody:     "next",
			wantResponse: bodyResponse(http.StatusOK, 4),
		}, {
			name:         "HandlerSendsStatus",
			next:         httpservertest.StatusHandler(http.StatusNotFound),
			wantStatus:   http.StatusNotFound,
			wantResponse: response(http.StatusNotFound),
		}, {
			name:         "HandlerWritesNothing",
			next:         httpservertest.NoOpHandler(),
			wantStatus:   http.StatusOK,
			wantResponse: response(http.StatusOK),
		}, {
			name:         "HandlerSetsHeader",
			next:         httpservertest.HeaderHandler(http.Header{"X-Test": {"1"}}, "next"),
			wantStatus:   http.StatusOK,
			wantBody:     "next",
			wantResponse: headerResponse(http.Header{"X-Test": {"1"}}, 4),
		}, {
			name:         "HandlerFlushes",
			next:         httpservertest.FlushHandler("next"),
			wantStatus:   http.StatusOK,
			wantBody:     "next",
			wantFlushed:  true,
			wantResponse: bodyResponse(http.StatusOK, 4),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			spy := &loggingtest.SpyResponseLogger{}
			sut := logging.LogResponse(spy).Chain(tc.next)
			r := httptest.NewRequest(http.MethodGet, "/account", nil)
			w := httptest.NewRecorder()
			wantLogs := []loggingtest.ResponseLog{{Request: r, Response: tc.wantResponse}}
			opts := cmp.Options{
				sameRequests(),
				equateResponses(),
				cmpopts.IgnoreFields(loggingtest.ResponseLog{}, "Latency"),
			}

			// Act
			sut.ServeHTTP(w, r)

			// Assert
			if got, want := w.Code, tc.wantStatus; !cmp.Equal(got, want) {
				t.Fatalf("ServeHTTP(...) = %d, want %d", got, want)
			}
			if got, want := w.Body.String(), tc.wantBody; !cmp.Equal(got, want) {
				t.Errorf("ServeHTTP(...) = %q, want %q", got, want)
			}
			if got, want := w.Flushed, tc.wantFlushed; !cmp.Equal(got, want) {
				t.Errorf("ServeHTTP(...) flushed = %t, want %t", got, want)
			}
			if got, want := spy.Logs, wantLogs; !cmp.Equal(got, want, opts) {
				t.Errorf("LogResponse(...) (-want +got):\n%s", cmp.Diff(want, got, opts))
			}
		})
	}
}

func TestLogResponse_NilLogger_Serves(t *testing.T) {
	t.Parallel()

	// Arrange
	sut := logging.LogResponse(nil).Chain(httpservertest.BodyHandler("next"))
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
