// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package auth

import (
	"github.com/bitwizeshift/go-http-middleware/httpserver"
	"github.com/bitwizeshift/go-http-middleware/httpserver/auth"
)

// AuthenticateIAP returns a [httpserver.Middleware] that admits only requests
// that carry a valid IAP JWT for audience, and stores the [auth.Subject] of
// the request for downstream handlers. Other requests receive
// [http.StatusUnauthorized].
func AuthenticateIAP(audience string) httpserver.Middleware {
	return auth.Authenticate(&IAPAuthenticator{Audience: audience})
}

// AuthenticateAPIGateway returns a [httpserver.Middleware] that admits only
// requests that carry a valid API Gateway ID token for audience and end-user
// claims, and stores the [auth.Subject] of the end user for downstream
// handlers. Other requests receive [http.StatusUnauthorized].
func AuthenticateAPIGateway(audience string) httpserver.Middleware {
	return auth.Authenticate(&APIGatewayAuthenticator{Audience: audience})
}
