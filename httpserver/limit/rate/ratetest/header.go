// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package ratetest

import (
	"maps"
	"net/http"
	"time"

	"github.com/bitwizeshift/go-http-middleware/httpserver/limit/rate"
)

// NoOpHeaderWriter returns a [rate.Headers] that writes nothing.
func NoOpHeaderWriter() rate.Headers {
	return noOpHeaderWriter{}
}

type noOpHeaderWriter struct{}

func (nohw noOpHeaderWriter) Write(http.Header, rate.Decision, time.Time) {}

var _ rate.Headers = (*noOpHeaderWriter)(nil)

// FixedHeaderWriter returns a [rate.Headers] that copies each field of
// fields into the header, whatever the decision.
//
// It is the double that reports whether a middleware calls its
// [rate.Headers]. A test gives it a field name that nothing else writes.
func FixedHeaderWriter(fields http.Header) rate.Headers {
	return fixedHeaderWriter{fields: fields.Clone()}
}

type fixedHeaderWriter struct {
	fields http.Header
}

func (fhw fixedHeaderWriter) Write(header http.Header, _ rate.Decision, _ time.Time) {
	maps.Copy(header, fhw.fields)
}

var _ rate.Headers = (*fixedHeaderWriter)(nil)
