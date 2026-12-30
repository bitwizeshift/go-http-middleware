// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package header

import "net/http"

// writer applies a [mutation] to the response header when the header is
// written.
type writer struct {
	http.ResponseWriter
	change  mutation
	written bool
}

func newWriter(w http.ResponseWriter, change mutation) *writer {
	return &writer{
		ResponseWriter: w,
		change:         change,
	}
}

// WriteHeader applies the change, then sends status.
func (w *writer) WriteHeader(status int) {
	w.apply()

	w.ResponseWriter.WriteHeader(status)
}

// Write applies the change, then writes b. [net/http] sends an implicit
// [net/http.StatusOK] on the first write, so the change holds here as well.
func (w *writer) Write(b []byte) (int, error) {
	w.apply()

	return w.ResponseWriter.Write(b)
}

// Unwrap returns the wrapped writer. [net/http.ResponseController] reaches
// Flush, Hijack, and the deadline methods through it.
func (w *writer) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

// apply runs the change once, and does nothing on each later call.
func (w *writer) apply() {
	if w.written {
		return
	}
	w.written = true

	w.change(w.Header())
}

var _ http.ResponseWriter = (*writer)(nil)
