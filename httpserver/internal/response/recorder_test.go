package response_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/bitwizeshift/go-http-middleware/httpserver/httpservertest"
	"github.com/bitwizeshift/go-http-middleware/httpserver/internal/response"
)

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

// twoStatusHandler sends first, then second. The second status must not
// reach the client.
type twoStatusHandler struct {
	first, second int
}

func (h *twoStatusHandler) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(h.first)
	w.WriteHeader(h.second)
}

var _ http.Handler = (*twoStatusHandler)(nil)

func TestRecorder_Response(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		next       http.Handler
		want       *http.Response
		wantStatus int
	}{
		{
			name: "WritesNothing",
			next: httpservertest.NoOpHandler(),
			want: &http.Response{
				Status:        http.StatusText(http.StatusOK),
				StatusCode:    http.StatusOK,
				Header:        nil,
				ContentLength: 0,
			},
			wantStatus: http.StatusOK,
		}, {
			name: "SendsStatus",
			next: httpservertest.StatusHandler(http.StatusNotFound),
			want: &http.Response{
				Status:        http.StatusText(http.StatusNotFound),
				StatusCode:    http.StatusNotFound,
				Header:        nil,
				ContentLength: 0,
			},
			wantStatus: http.StatusNotFound,
		}, {
			name: "WritesBody",
			next: httpservertest.BodyHandler("next"),
			want: &http.Response{
				Status:        http.StatusText(http.StatusOK),
				StatusCode:    http.StatusOK,
				Header:        nil,
				ContentLength: 4,
			},
			wantStatus: http.StatusOK,
		}, {
			name: "SetsHeader",
			next: httpservertest.HeaderHandler(http.Header{"X-Test": {"1"}}, "next"),
			want: &http.Response{
				Status:        http.StatusText(http.StatusOK),
				StatusCode:    http.StatusOK,
				Header:        http.Header{"X-Test": {"1"}},
				ContentLength: 4,
			},
			wantStatus: http.StatusOK,
		}, {
			name: "SendsStatusTwice",
			next: &twoStatusHandler{first: http.StatusAccepted, second: http.StatusNotFound},
			want: &http.Response{
				Status:        http.StatusText(http.StatusAccepted),
				StatusCode:    http.StatusAccepted,
				Header:        nil,
				ContentLength: 0,
			},
			wantStatus: http.StatusAccepted,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			w := httptest.NewRecorder()
			sut := &response.Recorder{ResponseWriter: w}
			r := httptest.NewRequest(http.MethodGet, "/account", nil)
			opts := equateResponses()

			// Act
			tc.next.ServeHTTP(sut, r)
			resp := sut.Response()

			// Assert
			if got, want := w.Code, tc.wantStatus; !cmp.Equal(got, want) {
				t.Fatalf("ServeHTTP(...) = %d, want %d", got, want)
			}
			if got, want := resp, tc.want; !cmp.Equal(got, want, opts) {
				t.Errorf("Response() (-want +got):\n%s", cmp.Diff(want, got, opts))
			}
		})
	}
}

func TestRecorder_Unwrap(t *testing.T) {
	t.Parallel()

	// Arrange
	w := httptest.NewRecorder()
	sut := &response.Recorder{ResponseWriter: w}

	// Act
	inner := sut.Unwrap()

	// Assert
	if got, want := inner, http.ResponseWriter(w); got != want {
		t.Errorf("Unwrap() = %v, want %v", got, want)
	}
}
