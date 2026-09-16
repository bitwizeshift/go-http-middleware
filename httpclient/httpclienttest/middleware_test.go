package httpclienttest_test

import (
	"net/http"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/bitwizeshift/go-http-middleware/httpclient/httpclienttest"
)

func TestAddHeader(t *testing.T) {
	t.Parallel()

	// Arrange
	req := newRequest(nil)
	wantHeader := http.Header{"X-Test": {"value"}, "X-Order": {"first"}}
	wantOriginal := http.Header{"X-Test": {"value"}}
	sut := httpclienttest.AddHeader("X-Order", "first")
	transport := sut.Chain(httpclienttest.EchoRoundTripper())

	// Act
	resp, err := transport.RoundTrip(req)

	// Assert
	if got, want := err, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("AddHeader(...).Chain(...).RoundTrip(...) = %v, want %v", got, want)
	}
	if got, want := resp.Request.Header, wantHeader; !cmp.Equal(got, want) {
		t.Errorf("AddHeader(...) Request.Header (-want +got):\n%s", cmp.Diff(want, got))
	}
	if got, want := req.Header, wantOriginal; !cmp.Equal(got, want) {
		t.Errorf("AddHeader(...) caller Header (-want +got):\n%s", cmp.Diff(want, got))
	}
}
