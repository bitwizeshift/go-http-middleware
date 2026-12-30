// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package response

import (
	"bytes"
	"cmp"
	"io"
	"net/http"
)

// Recorder records the status, the headers, and the byte count of the
// response that the next handler sends.
type Recorder struct {
	http.ResponseWriter
	status      int
	bytes       int64
	wroteHeader bool
	headers     http.Header
}

// WriteHeader sends status through the wrapped writer once. Later calls do
// nothing.
func (w *Recorder) WriteHeader(status int) {
	if w.wroteHeader {
		return
	}

	w.status = status
	w.wroteHeader = true
	w.headers = w.ResponseWriter.Header().Clone()
	w.ResponseWriter.WriteHeader(status)
}

// Write writes p through the wrapped writer and counts the bytes written. It
// sends [http.StatusOK] first if no status was sent.
func (w *Recorder) Write(p []byte) (int, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}

	n, err := w.ResponseWriter.Write(p)
	w.bytes += int64(n)

	return n, err
}

// Unwrap returns the wrapped writer. [http.ResponseController] reaches
// Flush, Hijack, and the deadline methods through it.
func (w *Recorder) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

// Response returns the response that the recorder observed. A handler that
// wrote nothing sends [http.StatusOK], so the response reports that status.
func (w *Recorder) Response() *http.Response {
	status := cmp.Or(w.status, http.StatusOK)
	headers := w.headers
	if headers == nil {
		headers = w.ResponseWriter.Header().Clone()
	}

	return &http.Response{
		Status:        http.StatusText(status),
		StatusCode:    status,
		Header:        headers,
		Body:          io.NopCloser(bytes.NewReader(nil)),
		ContentLength: w.bytes,
	}
}

var _ http.ResponseWriter = (*Recorder)(nil)
