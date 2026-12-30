// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package limit

import (
	"net/http"
	"strconv"
	"time"

	"github.com/bitwizeshift/go-http-middleware/httpserver"
)

// ConcurrentRequests returns a [httpserver.Middleware] that forwards at most n
// requests at one time. It sends [http.StatusServiceUnavailable] to a
// request that finds no free slot, with a Retry-After header of retryAfter in
// whole seconds. It does not forward that request to the next handler.
// It forwards each request if n is not positive.
func ConcurrentRequests(n int, retryAfter time.Duration) httpserver.Middleware {
	if n <= 0 {
		return forwardAll()
	}

	slots := make(chan struct{}, n)
	retry := strconv.FormatInt(seconds(retryAfter), 10)

	return httpserver.MiddlewareFunc(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			select {
			case slots <- struct{}{}:
				defer func() { <-slots }()
			default:
				w.Header().Set("Retry-After", retry)
				respond(w, http.StatusServiceUnavailable)
				return
			}

			next.ServeHTTP(w, r)
		})
	})
}

// forwardAll returns a [httpserver.Middleware] that forwards each request.
func forwardAll() httpserver.Middleware {
	return httpserver.MiddlewareFunc(func(next http.Handler) http.Handler {
		return next
	})
}

// respond sends status with the status text alone as the body.
func respond(w http.ResponseWriter, status int) {
	http.Error(w, http.StatusText(status), status)
}

// seconds returns d in whole seconds, and returns zero for a d below one
// second.
func seconds(d time.Duration) int64 {
	return max(int64(d/time.Second), 0)
}
