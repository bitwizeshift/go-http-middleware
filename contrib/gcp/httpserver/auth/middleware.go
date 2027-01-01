// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package auth

import (
	"github.com/bitwizeshift/go-http-middleware/httpserver"
	"github.com/bitwizeshift/go-http-middleware/httpserver/auth"
	"github.com/bitwizeshift/go-http-middleware/httpserver/auth/cred"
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

// AuthenticateServiceAccount returns middleware that admits requests carrying
// a Google bearer ID token for audience from the specified service account.
// Supply its unique numeric ID or verified email address.
func AuthenticateServiceAccount(audience, serviceAccount string) httpserver.Middleware {
	verifier := &ServiceAccountVerifier{Audience: audience, ServiceAccount: serviceAccount}
	return auth.Authenticate(auth.TokenAuthenticator(cred.Bearer(), verifier))
}

// AuthenticateCloudEndpoints returns middleware that verifies the ESPv2
// service account's ID token for audience and stores the forwarded end user.
// Supply the account's unique numeric ID or verified email address.
func AuthenticateCloudEndpoints(audience, serviceAccount string) httpserver.Middleware {
	return auth.Authenticate(&CloudEndpointsAuthenticator{
		Audience:       audience,
		ServiceAccount: serviceAccount,
	})
}
