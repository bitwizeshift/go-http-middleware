// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package auth

import (
	"net/http"

	"github.com/bitwizeshift/go-http-middleware/httpclient"
)

// BasicAuth returns an [httpclient.Middleware] that sets basic username and
// password/token authentication.
func BasicAuth(username, password string) httpclient.Middleware {
	return httpclient.MiddlewareFunc(func(next http.RoundTripper) http.RoundTripper {
		return httpclient.RoundTripperFunc(func(r *http.Request) (*http.Response, error) {
			req := r.Clone(r.Context())
			req.SetBasicAuth(username, password)
			return next.RoundTrip(req)
		})
	})
}

// BearerToken authenticates requests with a bearer token.
func BearerToken(token string) httpclient.Middleware {
	return Authorization("Bearer", token)
}

// Authorization authenticates requests using the specified scheme.
func Authorization(scheme, credentials string) httpclient.Middleware {
	return APIKey("Authorization", scheme+" "+credentials)
}

// APIKey authenticates requests using the specified header.
func APIKey(header, key string) httpclient.Middleware {
	return httpclient.MiddlewareFunc(func(next http.RoundTripper) http.RoundTripper {
		return httpclient.RoundTripperFunc(func(r *http.Request) (*http.Response, error) {
			req := r.Clone(r.Context())
			req.Header.Set(header, key)
			return next.RoundTrip(req)
		})
	})
}
