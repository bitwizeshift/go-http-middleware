// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package auth

import (
	"net/http"

	"github.com/bitwizeshift/go-http-middleware/httpclient"
	"golang.org/x/oauth2"
)

// Authenticate returns a [httpclient.Middleware] that authenticates each
// outgoing request with an access token from source. The token replaces the
// Authorization header of the request.
//
// The middleware gets a token from source for each request, and concurrent
// requests can use source at the same time. [oauth2.ReuseTokenSource] adapts a
// source so that it keeps a token until the token expires.
//
// If source returns an error, the round trip returns that error and the request
// is not forwarded to the next [http.RoundTripper].
func Authenticate(source oauth2.TokenSource) httpclient.Middleware {
	return httpclient.MiddlewareFunc(func(next http.RoundTripper) http.RoundTripper {
		return &oauth2.Transport{
			Source: source,
			Base:   next,
		}
	})
}
