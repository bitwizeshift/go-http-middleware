// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package httpservertest

import (
	"maps"
	"net/http"
)

// BodyHandler returns an [net/http.BodyHandler] that writes body and sends
// [net/http.StatusOK].
func BodyHandler(body string) http.Handler {
	return HeaderHandler(nil, body)
}

// HeaderHandler returns an [net/http.Handler] that writes each field of headers
// into the response, then writes body and sends [net/http.StatusOK].
//
// It is the double that reports which middleware holds a field. A test gives it
// the same field name that the middleware under test writes.
func HeaderHandler(headers http.Header, body string) http.Handler {
	return &headerHandler{
		headers: headers.Clone(),
		body:    body,
	}
}

type headerHandler struct {
	headers http.Header
	body    string
}

func (hh *headerHandler) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	maps.Copy(w.Header(), hh.headers)

	_, _ = w.Write([]byte(hh.body))
}

var _ http.Handler = (*headerHandler)(nil)

// NoOpHandler returns an [net/http.Handler] that writes nothing. The server
// sends [net/http.StatusOK] with an empty body for it.
//
// It is the double for a middleware that must hold when the next handler leaves
// the response untouched.
func NoOpHandler() http.Handler {
	return noOpHandler{}
}

type noOpHandler struct{}

func (noh noOpHandler) ServeHTTP(http.ResponseWriter, *http.Request) {}

var _ http.Handler = (*noOpHandler)(nil)

// StatusHandler returns an [net/http.Handler] that sends status and writes no
// body.
//
// It is the double for a handler that names its status, rather than one that
// leaves [net/http] to send [net/http.StatusOK] on the first write.
func StatusHandler(status int) http.Handler {
	return &statusHandler{status: status}
}

type statusHandler struct {
	status int
}

func (sh *statusHandler) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(sh.status)
}

var _ http.Handler = (*statusHandler)(nil)

// FlushHandler returns an [net/http.Handler] that writes body, then flushes the
// response through [net/http.ResponseController].
//
// It is the double that reports whether a middleware which wraps the
// [net/http.ResponseWriter] keeps the writer reachable.
func FlushHandler(body string) http.Handler {
	return &flushHandler{body: body}
}

type flushHandler struct {
	body string
}

func (fh *flushHandler) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	_, _ = w.Write([]byte(fh.body))

	_ = http.NewResponseController(w).Flush()
}

var _ http.Handler = (*flushHandler)(nil)

// PanicHandler returns an [net/http.Handler] that panics with value.
func PanicHandler(value any) http.Handler {
	return &panicHandler{value: value}
}

// AbortHandler returns an [net/http.Handler] that panics with
// [net/http.ErrAbortHandler], which ends a response without a report.
func AbortHandler() http.Handler {
	return PanicHandler(http.ErrAbortHandler)
}

type panicHandler struct {
	value any
}

func (ph *panicHandler) ServeHTTP(http.ResponseWriter, *http.Request) {
	panic(ph.value)
}

var _ http.Handler = (*panicHandler)(nil)
