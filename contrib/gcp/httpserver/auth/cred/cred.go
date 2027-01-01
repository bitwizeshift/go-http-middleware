// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package cred

import (
	"github.com/bitwizeshift/go-http-middleware/httpserver/auth/cred"
)

const (
	// iapAssertionHeader carries the JWT that IAP signs for a request.
	iapAssertionHeader = "X-Goog-IAP-JWT-Assertion"

	// apiGatewayUserInfoHeader carries the claims of the end user that API
	// Gateway authenticated.
	apiGatewayUserInfoHeader = "X-Apigateway-Api-Userinfo"

	// cloudEndpointHeader carries the claims of Cloud Endpoint user info.
	cloudEndpointHeader = "X-Endpoint-API-UserInfo"
)

// IAPAssertion returns a [cred.CredentialReader] that reads the JWT that IAP
// attaches to a request.
func IAPAssertion() cred.CredentialReader {
	return cred.Header(iapAssertionHeader)
}

// APIGatewayUserInfo returns a [cred.CredentialReader] that reads the end-user
// claims that API Gateway attaches to a request.
func APIGatewayUserInfo() cred.CredentialReader {
	return cred.Header(apiGatewayUserInfoHeader)
}

// CloudEndpointsUserInfo returns a reader for the end-user claims forwarded
// by Cloud Endpoints ESPv2. Authenticate the proxy before using these claims.
func CloudEndpointsUserInfo() cred.CredentialReader {
	return cred.Header(cloudEndpointHeader)
}
