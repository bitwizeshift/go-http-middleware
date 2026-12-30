// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package limit

import (
	"cmp"
	"net/http"
	"strconv"
	"time"

	"github.com/bitwizeshift/go-http-middleware/httpserver"
	"github.com/bitwizeshift/go-http-middleware/httpserver/limit/rate"
	"github.com/bitwizeshift/go-http-middleware/httpserver/requestkey"
)

// Requests is a [httpserver.Middleware] that forwards a request to the next
// middleware only if a given [rate.Limiter] allows the key that [cache.Keyer]
// assigns to it.
//
// It sends [http.StatusForbidden] to a request that Keyer cannot identify. It
// sends [http.StatusTooManyRequests] with a Retry-After header to a request
// that the Limiter refuses. It forwards a request without a decision, and
// without rate headers, if Limiter fails.
//
// If a Limiter rejects a request, but gives a reset time that is less than or
// equal to 0, the response will always send a "Retry-After" header of at least
// 1 second.
type Requests struct {
	// Keyer identifies the entity that each request counts against.
	Keyer requestkey.Keyer

	// Limiter decides whether each key may proceed.
	Limiter rate.Limiter

	// Headers are the set of HTTP headers to write to the response for the rate
	// limit decision. If unspecified, this defaults to GitHub-style rate limit
	// headers.
	Headers rate.Headers

	// ErrorPolicy receives each error that Requests encounters. It does nothing
	// if nil.
	ErrorPolicy ErrorPolicy
}

// Chain returns an [http.Handler] that applies r to each request before next.
func (r *Requests) Chain(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		key, err := r.Keyer.Key(req)
		if err != nil {
			r.policy().OnKeyError(req, err)
			respond(w, http.StatusForbidden)
			return
		}
		ctx := req.Context()
		decision, err := r.Limiter.Limit(ctx, key)
		if err != nil {
			r.policy().OnLimitError(req, err)
			next.ServeHTTP(w, req)
			return
		}

		now := r.now(decision)
		r.headers().Write(w.Header(), decision, now)
		if !decision.Allowed {
			// it should be impossible to get a '0' seconds, but clamp it to 1 as a
			// precaution
			retrySeconds := max(ceilSeconds(decision.Reset.Sub(now)), 1)
			retryAfter := strconv.FormatInt(retrySeconds, 10)
			w.Header().Set("Retry-After", retryAfter)
			respond(w, http.StatusTooManyRequests)
			return
		}

		next.ServeHTTP(w, req)
	})
}

// now returns the current time by the clock that decision reports.
func (r *Requests) now(decision rate.Decision) time.Time {
	if decision.Now.IsZero() {
		return time.Now()
	}
	return decision.Now
}

func (r *Requests) headers() rate.Headers {
	if r.Headers == nil {
		return rate.GitHubHeaders()
	}
	return r.Headers
}

func (r *Requests) policy() ErrorPolicy {
	return cmp.Or(r.ErrorPolicy, ErrorPolicy(noOpErrorPolicy{}))
}

var _ httpserver.Middleware = (*Requests)(nil)

// ceilSeconds returns d in whole seconds, rounded up, and returns zero for a
// d that is not positive.
func ceilSeconds(d time.Duration) int64 {
	if d <= 0 {
		return 0
	}
	return int64((d + time.Second - 1) / time.Second)
}
