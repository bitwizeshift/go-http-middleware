// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package limit

import (
	"cmp"
	"net/http"
	"time"

	"github.com/bitwizeshift/go-http-middleware/httpserver"
)

// Timeout returns a [Middleware] that wraps the provided [http.Handler] with a
// timeout handler. The timeout duration is specified by the `timeout` parameter.
//
// If the request takes longer than the specified duration, the handler will
// respond with the specified message -- or "Request timed out" if none are
// specified.
func Timeout(timeout time.Duration, msg string) httpserver.Middleware {
	return httpserver.MiddlewareFunc(func(next http.Handler) http.Handler {
		return http.TimeoutHandler(next, timeout, cmp.Or(msg, "Request timed out"))
	})
}
