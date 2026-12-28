package logging_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/bitwizeshift/go-http-middleware/httpserver/httpservertest"
	"github.com/bitwizeshift/go-http-middleware/httpserver/telemetry/logging"
	"github.com/bitwizeshift/go-http-middleware/httpserver/telemetry/logging/loggingtest"
)

// jsonLogger returns a logger that writes JSON entries without a time key to
// buf.
func jsonLogger(buf *bytes.Buffer) *slog.Logger {
	opts := &slog.HandlerOptions{
		Level: slog.LevelDebug,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if len(groups) == 0 && a.Key == slog.TimeKey {
				return slog.Attr{}
			}
			return a
		},
	}
	return slog.New(slog.NewJSONHandler(buf, opts))
}

// entry decodes the one JSON entry in buf.
func entry(t *testing.T, buf *bytes.Buffer) map[string]any {
	t.Helper()

	var fields map[string]any
	if err := json.Unmarshal(buf.Bytes(), &fields); err != nil {
		t.Fatalf("json.Unmarshal(%q) = %v, want nil", buf.String(), err)
	}
	return fields
}

func TestSlogRequestLogger_LogRequest(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		target string
		want   map[string]any
	}{
		{
			name:   "NoQuery",
			target: "/account",
			want: map[string]any{
				"level": "INFO",
				"msg":   "GET /account",
				"host":  "example.com",
			},
		}, {
			name:   "Query",
			target: "/account?page=2&sort=name",
			want: map[string]any{
				"level": "INFO",
				"msg":   "GET /account?page=2&sort=name",
				"host":  "example.com",
				"query": map[string]any{
					"page": "2",
					"sort": "name",
				},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			buf := &bytes.Buffer{}
			sut := &logging.SlogRequestLogger{Logger: jsonLogger(buf)}
			r := httptest.NewRequest(http.MethodGet, tc.target, nil)

			// Act
			sut.LogRequest(r)

			// Assert
			fields := entry(t, buf)
			if got, want := fields, tc.want; !cmp.Equal(got, want) {
				t.Errorf("LogRequest(...) (-want +got):\n%s", cmp.Diff(want, got))
			}
		})
	}
}

func TestLogRequest_Request_LogsAndServes(t *testing.T) {
	t.Parallel()

	// Arrange
	spy := &loggingtest.SpyRequestLogger{}
	sut := logging.LogRequest(spy).Chain(httpservertest.BodyHandler("next"))
	r := httptest.NewRequest(http.MethodGet, "/account", nil)
	w := httptest.NewRecorder()
	wantRequests := []*http.Request{r}

	// Act
	sut.ServeHTTP(w, r)

	// Assert
	if got, want := w.Code, http.StatusOK; !cmp.Equal(got, want) {
		t.Fatalf("ServeHTTP(...) = %d, want %d", got, want)
	}
	if got, want := w.Body.String(), "next"; !cmp.Equal(got, want) {
		t.Errorf("ServeHTTP(...) = %q, want %q", got, want)
	}
	if got, want := spy.Requests, wantRequests; !cmp.Equal(got, want, sameRequests()) {
		t.Errorf("LogRequest(...) = %v, want %v", got, want)
	}
}

func TestLogRequest_NilLogger_Serves(t *testing.T) {
	t.Parallel()

	// Arrange
	sut := logging.LogRequest(nil).Chain(httpservertest.BodyHandler("next"))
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
