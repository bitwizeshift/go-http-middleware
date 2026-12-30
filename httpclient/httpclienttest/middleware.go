// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package httpclienttest

import (
	"net/http"

	"github.com/bitwizeshift/go-http-middleware/httpclient"
)

// AddHeader returns a middleware that adds value to the key header of a clone
// of the request, then forwards the clone. The order of a chain of these
// middlewares is visible in the values of key.
func AddHeader(key, value string) httpclient.Middleware {
	return httpclient.MiddlewareFunc(func(next http.RoundTripper) http.RoundTripper {
		return roundTripperFunc(func(r *http.Request) (*http.Response, error) {
			r = r.Clone(r.Context())
			r.Header.Add(key, value)
			return next.RoundTrip(r)
		})
	})
}
