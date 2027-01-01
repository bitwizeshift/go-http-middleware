// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package auth verifies OAuth 2.0 access tokens for the
// [github.com/bitwizeshift/go-http-middleware/httpserver/auth] package.
//
// The package uses token introspection, which RFC 7662 defines. For each
// request, the server queries the authorization server whether the token is
// still active and what the token conveys. This method supports opaque tokens,
// and detects a token that was revoked before its expiration time.
//
// Verifiers are composed with a credential reader to authenticate the requests
// of a server. In this example, oauth2auth is this package and auth is the core
// package:
//
//	verifier := &oauth2auth.IntrospectionVerifier{
//		Introspector: &oauth2auth.HTTPIntrospector{
//			Endpoint:     "https://issuer.example/introspect",
//			ClientID:     "client-id",
//			ClientSecret: "client-secret",
//		},
//		Issuer:   "https://issuer.example",
//		Audience: "https://api.example",
//	}
//	middleware := auth.Authenticate(
//		auth.TokenAuthenticator(cred.Bearer(), verifier),
//	)
//
// # Caching
//
// Caching is supported in introspectors to decrease the number of calls to the
// authorization server.
// Specifying a longer TTL decreases the load on the authorization server, but
// will enable a revoked token to stay accepted for a longer time.
package auth
