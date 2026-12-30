// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package recoverytest

import (
	"net/http"

	"github.com/bitwizeshift/go-http-middleware/httpserver/recovery"
)

// NoOpPanicReporter returns a [httpserver.PanicReporter] that reports nothing.
// It suits a test that asserts on the response to a panic rather than on the
// report.
func NoOpPanicReporter() recovery.PanicReporter {
	return noOpPanicReporter{}
}

type noOpPanicReporter struct{}

func (nopr noOpPanicReporter) ReportPanic(*http.Request, any, []byte) {}

var _ recovery.PanicReporter = (*noOpPanicReporter)(nil)
