package httpservertest_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/bitwizeshift/go-http-middleware/httpserver/httpservertest"
)

// sniffedType is the Content-Type that [httptest.ResponseRecorder] detects for
// a text body that the handler leaves unnamed.
const sniffedType = "text/plain; charset=utf-8"

// recoverServe returns the value that handler panics with, and returns nil if
// handler panics with nothing.
func recoverServe(t *testing.T, handler http.Handler) (value any) {
	t.Helper()
	defer func() { value = recover() }()

	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
	return nil
}

func TestHandler(t *testing.T) {
	t.Parallel()

	// Arrange
	sut := httpservertest.BodyHandler("body")
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()

	// Act
	sut.ServeHTTP(w, r)

	// Assert
	if got, want := w.Code, http.StatusOK; !cmp.Equal(got, want) {
		t.Errorf("ServeHTTP(...) = %d, want %d", got, want)
	}
	if got, want := w.Body.String(), "body"; !cmp.Equal(got, want) {
		t.Errorf("ServeHTTP(...) = %q, want %q", got, want)
	}
}

func TestHeaderHandler(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		headers http.Header
		body    string
		want    http.Header
	}{
		{
			name:    "NoHeaders",
			headers: nil,
			body:    "body",
			want: http.Header{
				"Content-Type": {sniffedType},
			},
		}, {
			name:    "OneField",
			headers: http.Header{"Cache-Control": {"no-store"}},
			body:    "body",
			want: http.Header{
				"Cache-Control": {"no-store"},
				"Content-Type":  {sniffedType},
			},
		}, {
			name:    "TwoValuesInOneField",
			headers: http.Header{"Vary": {"Origin", "Accept"}},
			body:    "body",
			want: http.Header{
				"Vary":         {"Origin", "Accept"},
				"Content-Type": {sniffedType},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := httpservertest.HeaderHandler(tc.headers, tc.body)
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			w := httptest.NewRecorder()

			// Act
			sut.ServeHTTP(w, r)

			// Assert
			if got, want := w.Header(), tc.want; !cmp.Equal(got, want) {
				t.Errorf("ServeHTTP(...) = %v, want %v", got, want)
			}
			if got, want := w.Body.String(), tc.body; !cmp.Equal(got, want) {
				t.Errorf("ServeHTTP(...) = %q, want %q", got, want)
			}
		})
	}
}

func TestNoOpHandler(t *testing.T) {
	t.Parallel()

	// Arrange
	sut := httpservertest.NoOpHandler()
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()

	// Act
	sut.ServeHTTP(w, r)

	// Assert
	if got, want := w.Header(), (http.Header{}); !cmp.Equal(got, want) {
		t.Errorf("ServeHTTP(...) = %v, want %v", got, want)
	}
	if got, want := w.Body.String(), ""; !cmp.Equal(got, want) {
		t.Errorf("ServeHTTP(...) = %q, want %q", got, want)
	}
}

func TestStatusHandler(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		status int
	}{
		{
			name:   "NoContent",
			status: http.StatusNoContent,
		}, {
			name:   "Forbidden",
			status: http.StatusForbidden,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := httpservertest.StatusHandler(tc.status)
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			w := httptest.NewRecorder()

			// Act
			sut.ServeHTTP(w, r)

			// Assert
			if got, want := w.Code, tc.status; !cmp.Equal(got, want) {
				t.Fatalf("ServeHTTP(...) = %d, want %d", got, want)
			}
			if got, want := w.Body.String(), ""; !cmp.Equal(got, want) {
				t.Errorf("ServeHTTP(...) = %q, want %q", got, want)
			}
		})
	}
}

func TestFlushHandler(t *testing.T) {
	t.Parallel()

	// Arrange
	sut := httpservertest.FlushHandler("body")
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()

	// Act
	sut.ServeHTTP(w, r)

	// Assert
	if got, want := w.Flushed, true; !cmp.Equal(got, want) {
		t.Errorf("ServeHTTP(...) flushed = %t, want %t", got, want)
	}
	if got, want := w.Body.String(), "body"; !cmp.Equal(got, want) {
		t.Errorf("ServeHTTP(...) = %q, want %q", got, want)
	}
}

func TestPanicHandler(t *testing.T) {
	t.Parallel()

	errTest := errors.New("test error")

	testCases := []struct {
		name  string
		value any
		want  any
	}{
		{
			name:  "StringValue",
			value: "panic value",
			want:  "panic value",
		}, {
			name:  "ErrorValue",
			value: errTest,
			want:  errTest,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := httpservertest.PanicHandler(tc.value)

			// Act
			value := recoverServe(t, sut)

			// Assert
			if got, want := value, tc.want; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Errorf("ServeHTTP(...) = %v, want %v", got, want)
			}
		})
	}
}

func TestAbortHandler(t *testing.T) {
	t.Parallel()

	// Arrange
	sut := httpservertest.AbortHandler()

	// Act
	value := recoverServe(t, sut)

	// Assert
	if got, want := value, any(http.ErrAbortHandler); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Errorf("ServeHTTP(...) = %v, want %v", got, want)
	}
}
