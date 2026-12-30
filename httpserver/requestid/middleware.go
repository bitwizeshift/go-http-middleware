// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package requestid

import (
	"cmp"
	"context"
	"net/http"

	"github.com/bitwizeshift/go-http-middleware/httpserver"
)

// requestIDHeader is the header used for tracking request IDs.
const requestIDHeader = "X-Request-ID"

// Correlate returns a [httpserver.Middleware] that retrieves the header from
// the incoming request, or generates a new one if it is not present. The
// header will also be added to the outgoing response.
//
// The request ID can be retrieved with the [FromContext] utility.
//
// Use this Middleware if the semantics of your server treat the given request
// id header as cross-service correlated. If header is the zero value, the
// default is "X-Request-ID"
func Correlate(header string, generator Generator) httpserver.Middleware {
	header = cmp.Or(header, requestIDHeader)
	generator = cmp.Or(generator, DefaultGenerator)

	return httpserver.MiddlewareFunc(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id := r.Header.Get(header)
			if id == "" {
				id = generator.GenerateID()
				r.Header.Set(header, id)
			}
			w.Header().Set(header, id)

			ctx := r.Context()
			ctx = context.WithValue(ctx, ctxKeyRequestID, id)
			r = r.WithContext(ctx)

			next.ServeHTTP(w, r)
		})
	})
}

// Generate returns a [httpserver.Middleware] that generates a unique
// request ID for each incoming HTTP request. The generated ID is added to the
// request's context and the response headers, allowing for easy internal
// tracking of operations being handled.
//
// The request ID can be retrieved with the [FromContext] utility.
//
// Use this Middleware if the semantics of your server treat the given request
// id header as service-bound instead of cross-service correlated. If header is
// the zero value, the default is "X-Request-ID"
func Generate(header string, generator Generator) httpserver.Middleware {
	header = cmp.Or(header, requestIDHeader)
	generator = cmp.Or(generator, DefaultGenerator)

	return httpserver.MiddlewareFunc(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id := generator.GenerateID()
			r.Header.Set(header, id)
			w.Header().Set(header, id)

			ctx := r.Context()
			ctx = context.WithValue(ctx, ctxKeyRequestID, id)
			r = r.WithContext(ctx)

			next.ServeHTTP(w, r)
		})
	})
}
