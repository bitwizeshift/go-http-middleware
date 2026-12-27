package limit_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/bitwizeshift/go-http-middleware/httpserver/httpservertest"
	"github.com/bitwizeshift/go-http-middleware/httpserver/limit"
)

// bodyReader records the outcome of reading the request body.
type bodyReader struct {
	read int64
	err  error
}

func (br *bodyReader) ServeHTTP(_ http.ResponseWriter, r *http.Request) {
	br.read, br.err = io.Copy(io.Discard, r.Body)
}

var _ http.Handler = (*bodyReader)(nil)

// compareMaxBytesErrors returns a [cmp.Option] that compares two
// [net/http.MaxBytesError] values by the limit they report.
func compareMaxBytesErrors() cmp.Option {
	return cmp.Comparer(func(lhs, rhs *http.MaxBytesError) bool {
		return lhs.Limit == rhs.Limit
	})
}

func postRequest(body string) *http.Request {
	return httptest.NewRequest(http.MethodPost, "/account", strings.NewReader(body))
}

// chunkedRequest returns a request that declares no body length, as a client
// that sends a chunked body does.
func chunkedRequest(body string) *http.Request {
	r := postRequest(body)
	r.ContentLength = -1
	return r
}

func TestBodySize(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		limit      int64
		body       string
		wantStatus int
		wantBody   string
	}{
		{
			name:       "BodyBelowTheLimit",
			limit:      8,
			body:       "1234",
			wantStatus: http.StatusOK,
			wantBody:   "next",
		}, {
			name:       "BodyAtTheLimit",
			limit:      4,
			body:       "1234",
			wantStatus: http.StatusOK,
			wantBody:   "next",
		}, {
			name:       "BodyAboveTheLimit",
			limit:      3,
			body:       "1234",
			wantStatus: http.StatusRequestEntityTooLarge,
			wantBody:   http.StatusText(http.StatusRequestEntityTooLarge) + "\n",
		}, {
			name:       "EmptyBodyWithAZeroLimit",
			limit:      0,
			body:       "",
			wantStatus: http.StatusOK,
			wantBody:   "next",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := limit.BodySize(tc.limit).Chain(httpservertest.BodyHandler("next"))
			r := postRequest(tc.body)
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

func TestBodySize_BodyAboveTheLimit_WritesStatusHeader(t *testing.T) {
	t.Parallel()

	// Arrange
	wantHeader := http.Header{
		"Content-Type":           {"text/plain; charset=utf-8"},
		"X-Content-Type-Options": {"nosniff"},
	}
	sut := limit.BodySize(3).Chain(httpservertest.BodyHandler("next"))
	r := postRequest("1234")
	w := httptest.NewRecorder()

	// Act
	sut.ServeHTTP(w, r)

	// Assert
	if got, want := w.Header(), wantHeader; !cmp.Equal(got, want) {
		t.Errorf("ServeHTTP(...) = %v, want %v", got, want)
	}
}

func TestBodySize_UndeclaredLength(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		limit    int64
		body     string
		wantRead int64
		wantErr  error
	}{
		{
			name:     "BodyBelowTheLimit",
			limit:    8,
			body:     "1234",
			wantRead: 4,
			wantErr:  nil,
		}, {
			name:     "BodyAtTheLimit",
			limit:    4,
			body:     "1234",
			wantRead: 4,
			wantErr:  nil,
		}, {
			name:     "BodyAboveTheLimit",
			limit:    3,
			body:     "1234",
			wantRead: 3,
			wantErr:  &http.MaxBytesError{Limit: 3},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			next := &bodyReader{}
			sut := limit.BodySize(tc.limit).Chain(next)
			r := chunkedRequest(tc.body)
			w := httptest.NewRecorder()

			// Act
			sut.ServeHTTP(w, r)

			// Assert
			if got, want := next.err, tc.wantErr; !cmp.Equal(got, want, compareMaxBytesErrors()) {
				t.Fatalf("ReadBody(...) = %v, want %v", got, want)
			}
			if got, want := next.read, tc.wantRead; !cmp.Equal(got, want) {
				t.Errorf("ReadBody(...) = %d, want %d", got, want)
			}
		})
	}
}
