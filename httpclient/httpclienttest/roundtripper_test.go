package httpclienttest_test

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/bitwizeshift/go-http-middleware/httpclient/httpclienttest"
)

func newRequest(body io.Reader) *http.Request {
	r := httptest.NewRequest(http.MethodPost, "http://example.com/", body)
	r.Header.Set("X-Test", "value")
	return r
}

func readBody(t testing.TB, resp *http.Response) string {
	t.Helper()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("io.ReadAll: %v", err)
	}
	if err := resp.Body.Close(); err != nil {
		t.Fatalf("Body.Close: %v", err)
	}
	return string(body)
}

// comparePointers returns a [cmp.Option] that compares two pointers by
// identity.
func comparePointers[T any]() cmp.Option {
	return cmp.Comparer(func(lhs, rhs *T) bool {
		return lhs == rhs
	})
}

func TestEchoRoundTripper(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		body       io.Reader
		wantStatus int
		wantHeader http.Header
		wantBody   string
	}{
		{
			name:       "WithBody",
			body:       strings.NewReader("hello"),
			wantStatus: http.StatusOK,
			wantHeader: http.Header{"X-Test": {"value"}},
			wantBody:   "hello",
		},
		{
			name:       "WithoutBody",
			body:       nil,
			wantStatus: http.StatusOK,
			wantHeader: http.Header{"X-Test": {"value"}},
			wantBody:   "",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			req := newRequest(tc.body)
			sut := httpclienttest.EchoRoundTripper()

			// Act
			resp, err := sut.RoundTrip(req)
			body := readBody(t, resp)

			// Assert
			if got, want := err, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("EchoRoundTripper().RoundTrip(...) = %v, want %v", got, want)
			}
			if got, want := resp.StatusCode, tc.wantStatus; !cmp.Equal(got, want) {
				t.Errorf("EchoRoundTripper().RoundTrip(...) StatusCode = %v, want %v", got, want)
			}
			if got, want := resp.Header, tc.wantHeader; !cmp.Equal(got, want) {
				t.Errorf("EchoRoundTripper().RoundTrip(...) Header (-want +got):\n%s", cmp.Diff(want, got))
			}
			if got, want := body, tc.wantBody; !cmp.Equal(got, want) {
				t.Errorf("EchoRoundTripper().RoundTrip(...) Body = %q, want %q", got, want)
			}
			if got, want := resp.Request, req; !cmp.Equal(got, want, comparePointers[http.Request]()) {
				t.Errorf("EchoRoundTripper().RoundTrip(...) Request = %p, want %p", got, want)
			}
		})
	}
}

func TestFixedRoundTripper(t *testing.T) {
	t.Parallel()

	// Arrange
	req := newRequest(nil)
	fixed := &http.Response{StatusCode: http.StatusTeapot}
	sut := httpclienttest.FixedRoundTripper(fixed)

	// Act
	resp, err := sut.RoundTrip(req)

	// Assert
	if got, want := err, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("FixedRoundTripper(...).RoundTrip(...) = %v, want %v", got, want)
	}
	if got, want := resp, fixed; !cmp.Equal(got, want, comparePointers[http.Response]()) {
		t.Errorf("FixedRoundTripper(...).RoundTrip(...) = %p, want %p", got, want)
	}
}

func TestSequenceRoundTripper(t *testing.T) {
	t.Parallel()

	// Arrange
	req := newRequest(nil)
	first := &http.Response{StatusCode: http.StatusServiceUnavailable}
	second := &http.Response{StatusCode: http.StatusOK}
	want := []*http.Response{first, second, second}
	samePointer := comparePointers[http.Response]()
	sut := httpclienttest.SequenceRoundTripper(
		httpclienttest.FixedRoundTripper(first),
		httpclienttest.FixedRoundTripper(second),
	)

	// Act
	var responses []*http.Response
	var errs []error
	for range want {
		resp, err := sut.RoundTrip(req)
		responses = append(responses, resp)
		errs = append(errs, err)
	}

	// Assert
	if got, want := errs, []error{nil, nil, nil}; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("SequenceRoundTripper(...).RoundTrip(...) errors = %v, want %v", got, want)
	}
	if got, want := responses, want; !cmp.Equal(got, want, samePointer) {
		t.Errorf("SequenceRoundTripper(...) (-want +got):\n%s", cmp.Diff(want, got, samePointer))
	}
}

func TestErrRoundTripper(t *testing.T) {
	t.Parallel()

	// Arrange
	testErr := errors.New("test error")
	req := newRequest(strings.NewReader("hello"))
	sut := httpclienttest.ErrRoundTripper(testErr)

	// Act
	resp, err := sut.RoundTrip(req)

	// Assert
	if got, want := err, testErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("ErrRoundTripper(...).RoundTrip(...) = %v, want %v", got, want)
	}
	if got, want := resp, (*http.Response)(nil); !cmp.Equal(got, want) {
		t.Errorf("ErrRoundTripper(...).RoundTrip(...) = %v, want %v", got, want)
	}
}
