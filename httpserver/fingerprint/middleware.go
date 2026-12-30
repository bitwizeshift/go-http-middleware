// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package fingerprint

import (
	"cmp"
	"net/http"

	"github.com/bitwizeshift/go-http-middleware/httpserver"
)

// ErrorPolicy receives errors that [Fingerprinter] might return within the
// [Identify] middleware. This offers the client the opportunity to log or
// record fingerprinting failures.
type ErrorPolicy interface {
	// OnFingerprintError is called when a fingerprint operation fails.
	OnFingerprintError(r *http.Request, err error)
}

type noOpPolicy struct{}

func (noOpPolicy) OnFingerprintError(*http.Request, error) {}

// Identify returns a [httpserver.Middleware] that computes the fingerprint of
// each request with fingerprinter and carries it in the request context, which
// [From] retrieves.
//
// It forwards a request without a fingerprint if fingerprinter fails.
func Identify(fingerprinter Fingerprinter, policy ErrorPolicy) httpserver.Middleware {
	return httpserver.MiddlewareFunc(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			fp, err := fingerprinter.Fingerprint(r)
			if err != nil {
				cmp.Or(policy, ErrorPolicy(noOpPolicy{})).OnFingerprintError(r, err)
				next.ServeHTTP(w, r)
				return
			}
			ctx := r.Context()
			ctx = WithFingerprint(ctx, fp)
			r = r.WithContext(ctx)

			next.ServeHTTP(w, r)
		})
	})
}
