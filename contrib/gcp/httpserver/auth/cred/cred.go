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
