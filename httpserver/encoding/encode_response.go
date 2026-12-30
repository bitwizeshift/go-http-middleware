// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package encoding

import (
	"io"
	"net/http"

	"github.com/bitwizeshift/go-http-middleware/httpserver"
)

// EncodeResponse returns a [httpserver.Middleware] that encodes the
// response with the coding the client prefers among codings.
//
// It adds "Vary: Accept-Encoding" to each response. It leaves a response as it
// is when the client accepts none of the specified codings, when the handler
// set "Content-Encoding" itself, when the status carries no body, or when the
// handler writes no body. A response without a "Content-Type" header gets the
// type that [http] detects from the bytes the handler writes.
func EncodeResponse(codings ...Encoding) httpserver.Middleware {
	return httpserver.MiddlewareFunc(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Add(headerVary, headerAcceptEncoding)

			coding, ok := SelectEncoding(r, codings...)
			if !ok {
				next.ServeHTTP(w, r)
				return
			}

			ew := newWriter(w, coding)
			next.ServeHTTP(ew, r)
			ew.close()
		})
	})
}

// flusher is what an encoder implements so that a flush reaches the client.
type flusher interface {
	Flush() error
}

// writer encodes a response with a coding, once the status shows that the
// response can carry an encoded body.
type writer struct {
	http.ResponseWriter
	coding  Encoding
	encoder io.WriteCloser
	status  int
	decided bool
}

func newWriter(w http.ResponseWriter, coding Encoding) *writer {
	return &writer{ResponseWriter: w, coding: coding}
}

// WriteHeader decides whether to encode. It sends status at once for a
// response that passes through, and otherwise holds it until the first write.
func (w *writer) WriteHeader(status int) {
	if !w.decide(status) {
		w.ResponseWriter.WriteHeader(status)
	}
}

// Write decides whether to encode, then writes b. [net/http] sends an
// implicit [net/http.StatusOK] on the first write, so the decision holds here
// as well.
func (w *writer) Write(b []byte) (int, error) {
	if !w.decide(http.StatusOK) {
		return w.ResponseWriter.Write(b)
	}
	w.commit(b)

	return w.encoder.Write(b)
}

// FlushError sends the held status, flushes the encoder, then flushes the
// wrapped writer. It returns the first error.
func (w *writer) FlushError() error {
	if !w.decide(http.StatusOK) {
		return w.flush()
	}
	if w.status != 0 {
		w.commit(nil)
		if err := w.flush(); err != nil {
			return err
		}
	}
	if f, ok := w.encoder.(flusher); ok {
		if err := f.Flush(); err != nil {
			return err
		}
	}

	return w.flush()
}

// Flush calls FlushError and drops the error, for a handler that asserts
// [net/http.Flusher].
func (w *writer) Flush() {
	_ = w.FlushError()
}

// Unwrap returns the wrapped writer. [net/http.ResponseController] reaches
// Hijack and the deadline methods through it.
func (w *writer) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

// decide opens the encoder once when status permits a body, and does nothing
// on each later call. It reports whether the response is encoded.
func (w *writer) decide(status int) bool {
	if w.decided {
		return w.encoder != nil
	}
	w.decided = true

	if !w.encodable(status) {
		return false
	}
	encoder, err := w.coding.Encoder.EncodeResponse(w.ResponseWriter)
	if err != nil {
		return false
	}
	w.encoder = encoder
	w.status = status
	w.Header().Set(headerContentEncoding, w.coding.Name)
	w.Header().Del(headerContentLength)
	return true
}

// encodable reports whether a response with status can carry an encoded body.
// A response the handler encoded itself, an informational response, and a
// response without content cannot.
func (w *writer) encodable(status int) bool {
	if w.Header().Get(headerContentEncoding) != "" {
		return false
	}
	return status >= http.StatusOK &&
		status != http.StatusNoContent &&
		status != http.StatusNotModified
}

// commit sends the held status once, before the first encoded bytes reach the
// wrapped writer. It sets Content-Type from b when the handler set none, as
// [net/http] does from the first bytes it receives.
func (w *writer) commit(b []byte) {
	if w.status == 0 {
		return
	}
	if len(b) > 0 && w.Header().Get(headerContentType) == "" {
		w.Header().Set(headerContentType, http.DetectContentType(b))
	}
	w.ResponseWriter.WriteHeader(w.status)
	w.status = 0
}

// close sends the held status as a plain response when the handler wrote no
// body, and otherwise closes the encoder so that the trailer reaches the
// client.
func (w *writer) close() {
	if w.encoder == nil {
		return
	}
	if w.status != 0 {
		w.Header().Del(headerContentEncoding)
		w.ResponseWriter.WriteHeader(w.status)
		return
	}
	_ = w.encoder.Close()
}

// flush flushes the wrapped writer.
func (w *writer) flush() error {
	return http.NewResponseController(w.ResponseWriter).Flush()
}

var _ http.ResponseWriter = (*writer)(nil)
var _ http.Flusher = (*writer)(nil)
