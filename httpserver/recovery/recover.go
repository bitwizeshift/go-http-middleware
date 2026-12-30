// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package recovery

import (
	"cmp"
	"log/slog"
	"net/http"
	"runtime"

	"github.com/bitwizeshift/go-http-middleware/httpserver"
)

// stackSize is the size of the buffer that holds the stack of a panic.
const stackSize = 8 << 10

// PanicReporter receives a panic recovered from a handler.
type PanicReporter interface {
	// ReportPanic reports value, recovered from the handler that served r. The
	// stack is the one recorded where the panic was recovered.
	ReportPanic(r *http.Request, value any, stack []byte)
}

// PanicReporterFunc is a function type that implements [PanicReporter].
type PanicReporterFunc func(r *http.Request, value any, stack []byte)

// ReportPanic calls f.
func (f PanicReporterFunc) ReportPanic(r *http.Request, value any, stack []byte) {
	f(r, value, stack)
}

var _ PanicReporter = (*PanicReporterFunc)(nil)

// DefaultPanicReporter reports each panic to [log/slog.Default] at error level,
// with the method, the path, and the stack.
var DefaultPanicReporter PanicReporter = defaultPanicReporter{}

type defaultPanicReporter struct{}

func (dpr defaultPanicReporter) ReportPanic(r *http.Request, value any, stack []byte) {
	slog.Default().LogAttrs(r.Context(), slog.LevelError, "panic",
		slog.Any("panic", value),
		slog.String("method", r.Method),
		slog.String("path", r.URL.Path),
		slog.String("stack", string(stack)),
	)
}

var _ PanicReporter = (*defaultPanicReporter)(nil)

// Recover returns a [Middleware] that recovers a panic from the next handler.
// It reports the panic to reporter, then sends
// [http.StatusInternalServerError]. It uses [DefaultPanicReporter] if
// reporter is nil.
//
// It panics again with [http.ErrAbortHandler]. The server uses that value
// to end a response without a report.
func Recover(reporter PanicReporter) httpserver.Middleware {
	reporter = cmp.Or(reporter, DefaultPanicReporter)

	return httpserver.MiddlewareFunc(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer recoverPanic(w, r, reporter)

			next.ServeHTTP(w, r)
		})
	})
}

// recoverPanic recovers a panic from the handler that served r, reports it to
// reporter, and sends [http.StatusInternalServerError]. It must be deferred
// directly, so that [recover] returns the panic value.
func recoverPanic(w http.ResponseWriter, r *http.Request, reporter PanicReporter) {
	value := recover()
	if value == nil {
		return
	}
	if value == http.ErrAbortHandler { //nolint:errorlint // net/http compares this value by identity.
		panic(value)
	}

	reporter.ReportPanic(r, value, stack())

	status := http.StatusInternalServerError
	http.Error(w, http.StatusText(status), status)
}

// stack returns the stack of the goroutine that recovered a panic.
func stack() []byte {
	buf := make([]byte, stackSize)
	return buf[:runtime.Stack(buf, false)]
}
