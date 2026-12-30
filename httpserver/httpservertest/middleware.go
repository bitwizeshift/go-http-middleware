// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package httpservertest

import (
	"net/http"

	"github.com/bitwizeshift/go-http-middleware/httpserver"
)

// PrependBody returns a middleware that prepends the given string to the
// response body. This responds implicitly with a 200 OK status code.
func PrependBody(str string) httpserver.Middleware {
	return httpserver.MiddlewareFunc(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(str))
			next.ServeHTTP(w, r)
		})
	})
}
