package loggingtest_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/bitwizeshift/go-http-middleware/httpserver/telemetry/logging/loggingtest"
)

// sameRequests returns a [cmp.Option] that treats two [http.Request] pointers
// as equal when they point to the same request.
func sameRequests() cmp.Option {
	return cmp.Comparer(func(lhs, rhs *http.Request) bool {
		return lhs == rhs
	})
}

// equateResponses returns a [cmp.Option] that compares two [http.Response]
// values on the fields that a [telemetry.ResponseLogger] receives: the
// status, the status code, the header, and the content length.
func equateResponses() cmp.Option {
	return cmp.Options{
		cmpopts.IgnoreFields(http.Response{},
			"Proto", "ProtoMajor", "ProtoMinor", "Body", "TransferEncoding",
			"Close", "Uncompressed", "Trailer", "Request", "TLS",
		),
		cmpopts.EquateEmpty(),
	}
}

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
	if got, want := sut.Requests, wantRequests; !cmp.Equal(got, want, sameRequests()) {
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
	opts := cmp.Options{sameRequests(), equateResponses()}
	if got, want := sut.Logs, wantLogs; !cmp.Equal(got, want, opts) {
		t.Errorf("LogResponse(...) = %v, want %v", got, want)
	}
}
