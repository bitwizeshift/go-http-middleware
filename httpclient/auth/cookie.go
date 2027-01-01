// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package auth

import (
	"net/http"

	"github.com/bitwizeshift/go-http-middleware/httpclient"
)

// Cookie returns an [httpclient.Middleware] that sets up authentication in
// requests using a named cookie.
func Cookie(name, value string) httpclient.Middleware {
	return CookieSource(name, FixedToken(value))
}

// CookieSource returns an [httpclient.Middleware] that sets up authentication
// in requests using a named cookie with values obtained from source.
func CookieSource(name string, source TokenSource) httpclient.Middleware {
	return httpclient.MiddlewareFunc(func(next http.RoundTripper) http.RoundTripper {
		return httpclient.RoundTripperFunc(func(r *http.Request) (*http.Response, error) {
			token, err := source.Token(r.Context())
			if err == nil && token.Value == "" {
				err = ErrEmptyAuthToken
			}
			if err != nil {
				if r.Body != nil {
					_ = r.Body.Close()
				}
				return nil, err
			}

			req := r.Clone(r.Context())
			req.AddCookie(&http.Cookie{
				Name:  name,
				Value: token.Value,
			})
			return next.RoundTrip(req)
		})
	})
}
