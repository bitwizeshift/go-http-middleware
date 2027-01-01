// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package auth

import (
	"context"

	"github.com/bitwizeshift/go-http-middleware/httpclient"
	"github.com/bitwizeshift/go-http-middleware/httpclient/auth"
)

// ServerlessAuthorization returns middleware that sends an ID token from
// source in the X-Serverless-Authorization header for Cloud Run.
func ServerlessAuthorization(source auth.TokenSource) httpclient.Middleware {
	return auth.APIKeySource("X-Serverless-Authorization", bearer(source))
}

// ProxyAuthorization returns middleware that sends a bearer token from
// source in the Proxy-Authorization header for Identity-Aware Proxy.
func ProxyAuthorization(source auth.TokenSource) httpclient.Middleware {
	return auth.APIKeySource("Proxy-Authorization", bearer(source))
}

func bearer(source auth.TokenSource) auth.TokenSource {
	return auth.TokenSourceFunc(func(ctx context.Context) (auth.Token, error) {
		token, err := source.Token(ctx)
		if err != nil {
			return auth.Token{}, err
		}
		if token.Value != "" {
			token.Value = "Bearer " + token.Value
		}
		return token, nil
	})
}
