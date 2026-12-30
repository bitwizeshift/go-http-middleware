// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package limit

import (
	"net/http"

	"github.com/bitwizeshift/go-http-middleware/httpserver"
)

// BodySize returns a [httpserver.Middleware] that limits the request body to n
// bytes.
//
// It sends [http.StatusRequestEntityTooLarge] if the request declares a
// longer body. It otherwise replaces the body with a reader that fails past n
// bytes. The next handler reads that failure as a [http.MaxBytesError].
func BodySize(n int64) httpserver.Middleware {
	return httpserver.MiddlewareFunc(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.ContentLength > n {
				respond(w, http.StatusRequestEntityTooLarge)
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, n)

			next.ServeHTTP(w, r)
		})
	})
}
