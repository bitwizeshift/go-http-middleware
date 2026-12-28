package requestid_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bitwizeshift/go-http-middleware/httpserver/requestid"
	"github.com/bitwizeshift/go-http-middleware/httpserver/requestid/requestidtest"
	"github.com/google/go-cmp/cmp"
)

const requestIDHeader = "X-Request-ID"

// requestIDRequest returns a request whose X-Request-ID header is value. An
// empty value leaves the header absent.
func requestIDRequest(value string) *http.Request {
	r := httptest.NewRequest(http.MethodGet, "/account", nil)
	if value != "" {
		r.Header.Set(requestIDHeader, value)
	}
	return r
}

// requestIDHandler records the request ID that [requestid.RequestIDFromContext]
// reports for the request it serves, and the X-Request-ID header the request
// carries.
type requestIDHandler struct {
	id     string
	ok     bool
	header string
}

func (rh *requestIDHandler) ServeHTTP(_ http.ResponseWriter, r *http.Request) {
	rh.id, rh.ok = requestid.RequestIDFromContext(r.Context())
	rh.header = r.Header.Get(requestIDHeader)
}

var _ http.Handler = (*requestIDHandler)(nil)

func TestCorrelateRequestID(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		generator requestid.Generator
		header    string
		want      string
	}{
		{
			name:      "HeaderPresent",
			generator: requestidtest.FixedGenerator("generated"),
			header:    "incoming",
			want:      "incoming",
		}, {
			name:      "HeaderAbsent",
			generator: requestidtest.FixedGenerator("generated"),
			header:    "",
			want:      "generated",
		}, {
			name:      "NilGeneratorHeaderPresent",
			generator: nil,
			header:    "incoming",
			want:      "incoming",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			next := &requestIDHandler{}
			sut := requestid.Correlate(requestIDHeader, tc.generator).Chain(next)
			r := requestIDRequest(tc.header)
			w := httptest.NewRecorder()

			// Act
			sut.ServeHTTP(w, r)

			// Assert
			if got, want := w.Code, http.StatusOK; !cmp.Equal(got, want) {
				t.Fatalf("CorrelateRequestID(...) status = %d, want %d", got, want)
			}
			if got, want := next.ok, true; !cmp.Equal(got, want) {
				t.Fatalf("CorrelateRequestID(...) context ok = %v, want %v", got, want)
			}
			if got, want := next.id, tc.want; !cmp.Equal(got, want) {
				t.Errorf("CorrelateRequestID(...) context id = %v, want %v", got, want)
			}
			if got, want := next.header, tc.want; !cmp.Equal(got, want) {
				t.Errorf("CorrelateRequestID(%q) header = %v, want %v", requestIDHeader, got, want)
			}
			if got, want := w.Header().Get(requestIDHeader), tc.want; !cmp.Equal(got, want) {
				t.Errorf("CorrelateRequestID(%q) header value = %v, want %v", requestIDHeader, got, want)
			}
		})
	}
}

func TestGenerateRequestID(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		generator requestid.Generator
		header    string
		want      string
	}{
		{
			name:      "HeaderAbsent",
			generator: requestidtest.FixedGenerator("generated"),
			header:    "",
			want:      "generated",
		}, {
			name:      "HeaderPresent",
			generator: requestidtest.FixedGenerator("generated"),
			header:    "incoming",
			want:      "generated",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			next := &requestIDHandler{}
			sut := requestid.Generate(requestIDHeader, tc.generator).Chain(next)
			r := requestIDRequest(tc.header)
			w := httptest.NewRecorder()

			// Act
			sut.ServeHTTP(w, r)

			// Assert
			if got, want := w.Code, http.StatusOK; !cmp.Equal(got, want) {
				t.Fatalf("CorrelateRequestID(...) status = %d, want %d", got, want)
			}
			if got, want := next.ok, true; !cmp.Equal(got, want) {
				t.Fatalf("CorrelateRequestID(...) ok = %v, want %v", got, want)
			}
			if got, want := next.id, tc.want; !cmp.Equal(got, want) {
				t.Errorf("CorrelateRequestID(...) id = %v, want %v", got, want)
			}
			if got, want := next.header, tc.want; !cmp.Equal(got, want) {
				t.Errorf("CorrelateRequestID(%q) header = %v, want %v", requestIDHeader, got, want)
			}
			if got, want := w.Header().Get(requestIDHeader), tc.want; !cmp.Equal(got, want) {
				t.Errorf("CorrelateRequestID(%q) header value = %v, want %v", requestIDHeader, got, want)
			}
		})
	}
}
