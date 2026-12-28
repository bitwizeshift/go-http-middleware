package loggingtest_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/bitwizeshift/go-http-middleware/httpserver/telemetry/logging/loggingtest"
	"github.com/bitwizeshift/go-http-middleware/httpserver/telemetry/telemetrytest"
)

func response(status int) *http.Response {
	return &http.Response{
		Status:     http.StatusText(status),
		StatusCode: status,
	}
}

func TestSpyRequestLogger_LogRequest_RecordsRequest(t *testing.T) {
	t.Parallel()

	// Arrange
	sut := &loggingtest.SpyRequestLogger{}
	r := httptest.NewRequest(http.MethodGet, "/account", nil)
	wantRequests := []*http.Request{r}

	// Act
	sut.LogRequest(r)

	// Assert
	if got, want := sut.Requests, wantRequests; !cmp.Equal(got, want, telemetrytest.SameRequests()) {
		t.Errorf("LogRequest(...) = %v, want %v", got, want)
	}
}

func TestSpyResponseLogger_LogResponse_RecordsCall(t *testing.T) {
	t.Parallel()

	// Arrange
	sut := &loggingtest.SpyResponseLogger{}
	r := httptest.NewRequest(http.MethodGet, "/account", nil)
	resp := response(http.StatusOK)
	wantLogs := []loggingtest.ResponseLog{{
		Latency:  time.Second,
		Request:  r,
		Response: resp,
	}}

	// Act
	sut.LogResponse(time.Second, r, resp)

	// Assert
	opts := cmp.Options{telemetrytest.SameRequests(), telemetrytest.EquateResponses()}
	if got, want := sut.Logs, wantLogs; !cmp.Equal(got, want, opts) {
		t.Errorf("LogResponse(...) = %v, want %v", got, want)
	}
}
