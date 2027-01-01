// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package auth

import (
	"net/http"

	"github.com/bitwizeshift/go-http-middleware/httpclient"
)

// BearerTokenSource authenticates requests with tokens from source.
//
// The round trip returns the error of source, or [ErrEmptyAuthToken] if the
// token is empty.
func BearerTokenSource(source TokenSource) httpclient.Middleware {
	return AuthorizationSource("Bearer", source)
}

// AuthorizationSource authenticates requests with tokens from source using the
// specified scheme.
//
// The round trip returns the error of source, or [ErrEmptyAuthToken] if the
// token is empty.
func AuthorizationSource(scheme string, source TokenSource) httpclient.Middleware {
	return genericAPIKeySource("Authorization", scheme+" ", source)
}

// APIKeySource authenticates requests using the specified header using the
// given token source.
//
// The round trip returns the error of source, or [ErrEmptyAuthToken] if the
// token is empty.
func APIKeySource(header string, source TokenSource) httpclient.Middleware {
	return genericAPIKeySource(header, "", source)
}

func genericAPIKeySource(header, prefix string, source TokenSource) httpclient.Middleware {
	return httpclient.MiddlewareFunc(func(next http.RoundTripper) http.RoundTripper {
		return httpclient.RoundTripperFunc(func(r *http.Request) (*http.Response, error) {
			ctx := r.Context()
			token, err := source.Token(ctx)
			if err == nil && token.Value == "" {
				err = ErrEmptyAuthToken
			}
			if err != nil {
				if r.Body != nil {
					_ = r.Body.Close()
				}
				return nil, err
			}

			req := r.Clone(ctx)
			req.Header.Set(header, prefix+token.Value)
			return next.RoundTrip(req)
		})
	})
}
