package recovery_test

import (
	"bytes"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/bitwizeshift/go-http-middleware/httpserver/httpservertest"
	"github.com/bitwizeshift/go-http-middleware/httpserver/recovery"
)

// reporter records the panic that [httpserver.Recover] hands to it.
type reporter struct {
	request *http.Request
	value   any
	stack   []byte
}

func (rep *reporter) ReportPanic(r *http.Request, value any, stack []byte) {
	rep.request = r
	rep.value = value
	rep.stack = stack
}

var _ recovery.PanicReporter = (*reporter)(nil)

// recoverServe returns the value that handler panics with, and returns nil if
// handler panics with nothing.
func recoverServe(t *testing.T, handler http.Handler) (value any) {
	t.Helper()
	defer func() { value = recover() }()

	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/account", nil))
	return nil
}

// captureLog replaces the default logger with one that writes to the returned
// buffer, and restores the previous logger when the test ends.
func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	buf := &bytes.Buffer{}
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(buf, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	return buf
}

func TestRecover(t *testing.T) {
	t.Parallel()

	errTest := errors.New("test error")

	testCases := []struct {
		name       string
		next       http.Handler
		wantStatus int
		wantBody   string
		wantValue  any
	}{
		{
			name:       "HandlerPanicsWithAString",
			next:       httpservertest.PanicHandler("panic value"),
			wantStatus: http.StatusInternalServerError,
			wantBody:   http.StatusText(http.StatusInternalServerError) + "\n",
			wantValue:  "panic value",
		}, {
			name:       "HandlerPanicsWithAnError",
			next:       httpservertest.PanicHandler(errTest),
			wantStatus: http.StatusInternalServerError,
			wantBody:   http.StatusText(http.StatusInternalServerError) + "\n",
			wantValue:  errTest,
		}, {
			name:       "HandlerReturns",
			next:       httpservertest.BodyHandler("next"),
			wantStatus: http.StatusOK,
			wantBody:   "next",
			wantValue:  nil,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			rep := &reporter{}
			sut := recovery.Recover(rep).Chain(tc.next)
			r := httptest.NewRequest(http.MethodGet, "/account", nil)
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
			if got, want := rep.value, tc.wantValue; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Errorf("ReportPanic(...) = %v, want %v", got, want)
			}
		})
	}
}

func TestRecover_HandlerPanics_ReportsRequestAndStack(t *testing.T) {
	t.Parallel()

	// Arrange
	rep := &reporter{}
	sut := recovery.Recover(rep).Chain(httpservertest.PanicHandler("panic value"))
	r := httptest.NewRequest(http.MethodGet, "/account", nil)
	w := httptest.NewRecorder()

	// Act
	sut.ServeHTTP(w, r)

	// Assert
	if got, want := rep.request.Method, http.MethodGet; !cmp.Equal(got, want) {
		t.Errorf("ReportPanic(...) method = %q, want %q", got, want)
	}
	if got, want := rep.request.URL.Path, "/account"; !cmp.Equal(got, want) {
		t.Errorf("ReportPanic(...) path = %q, want %q", got, want)
	}

	goroutine := strings.HasPrefix(string(rep.stack), "goroutine ")
	if got, want := goroutine, true; !cmp.Equal(got, want) {
		t.Errorf("ReportPanic(...) stack starts with %q = %t, want %t", "goroutine ", got, want)
	}
}

func TestPanicReporterFunc(t *testing.T) {
	t.Parallel()

	// Arrange
	rep := &reporter{}
	sut := recovery.PanicReporterFunc(rep.ReportPanic)
	r := httptest.NewRequest(http.MethodGet, "/account", nil)
	stack := []byte("goroutine 1 [running]:")

	// Act
	sut.ReportPanic(r, "panic value", stack)

	// Assert
	if got, want := rep.value, any("panic value"); !cmp.Equal(got, want) {
		t.Errorf("ReportPanic(...) value = %v, want %v", got, want)
	}
	if got, want := rep.stack, stack; !cmp.Equal(got, want) {
		t.Errorf("ReportPanic(...) stack = %q, want %q", got, want)
	}
	if got, want := rep.request.URL.Path, "/account"; !cmp.Equal(got, want) {
		t.Errorf("ReportPanic(...) path = %q, want %q", got, want)
	}
}

func TestRecover_HandlerAborts_PanicsAgain(t *testing.T) {
	t.Parallel()

	// Arrange
	rep := &reporter{}
	sut := recovery.Recover(rep).Chain(httpservertest.AbortHandler())

	// Act
	value := recoverServe(t, sut)

	// Assert
	if got, want := value, any(http.ErrAbortHandler); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("ServeHTTP(...) = %v, want %v", got, want)
	}
	if got, want := rep.value, any(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Errorf("ReportPanic(...) = %v, want %v", got, want)
	}
}

func TestRecover_NilReporter_ReportsToDefaultLogger(t *testing.T) {
	// Arrange
	buf := captureLog(t)
	sut := recovery.Recover(nil).Chain(httpservertest.PanicHandler("panic value"))
	r := httptest.NewRequest(http.MethodGet, "/account", nil)
	w := httptest.NewRecorder()

	// Act
	sut.ServeHTTP(w, r)

	// Assert
	if got, want := w.Code, http.StatusInternalServerError; !cmp.Equal(got, want) {
		t.Fatalf("ServeHTTP(...) = %d, want %d", got, want)
	}

	entry := buf.String()

	hasValue := strings.Contains(entry, "panic value")
	if got, want := hasValue, true; !cmp.Equal(got, want) {
		t.Errorf("log holds the panic value = %t, want %t", got, want)
	}

	hasMethod := strings.Contains(entry, http.MethodGet)
	if got, want := hasMethod, true; !cmp.Equal(got, want) {
		t.Errorf("log holds the method = %t, want %t", got, want)
	}

	hasPath := strings.Contains(entry, "/account")
	if got, want := hasPath, true; !cmp.Equal(got, want) {
		t.Errorf("log holds the path = %t, want %t", got, want)
	}
}
