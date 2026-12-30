// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package cache

import (
	"bytes"
	"net/http"
)

// recorder forwards a response to the wrapped writer and keeps a copy of it.
type recorder struct {
	http.ResponseWriter
	status int
	header http.Header
	body   bytes.Buffer
}

func newRecorder(w http.ResponseWriter) *recorder {
	return &recorder{ResponseWriter: w}
}

// WriteHeader records status and the header, then sends status.
func (rec *recorder) WriteHeader(status int) {
	rec.capture(status)

	rec.ResponseWriter.WriteHeader(status)
}

// Write records the body, then writes b. [net/http] sends an implicit
// [net/http.StatusOK] on the first write, so the record holds that status
// when WriteHeader did not run.
func (rec *recorder) Write(b []byte) (int, error) {
	rec.capture(http.StatusOK)
	if rec.storable() {
		rec.body.Write(b)
	}

	return rec.ResponseWriter.Write(b)
}

// Unwrap returns the wrapped writer. [http.ResponseController] reaches
// Flush, Hijack, and the deadline methods through it.
func (rec *recorder) Unwrap() http.ResponseWriter {
	return rec.ResponseWriter
}

// capture records status and a copy of the header once, and does nothing on
// each later call.
func (rec *recorder) capture(status int) {
	if rec.status != 0 {
		return
	}
	rec.status = status
	rec.header = rec.Header().Clone()
}

// storable reports whether the recorded response has a 2xx status. A
// response that the handler left untouched counts as [net/http.StatusOK],
// because that is the status [net/http] sends for it.
func (rec *recorder) storable() bool {
	status := rec.entry().Status
	return status >= 200 && status < 300
}

// entry returns the recorded response.
func (rec *recorder) entry() entry {
	rec.capture(http.StatusOK)
	return entry{
		Status: rec.status,
		Header: rec.header,
		Body:   rec.body.Bytes(),
	}
}

var _ http.ResponseWriter = (*recorder)(nil)
