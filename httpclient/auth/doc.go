// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package auth provides client middleware that adds a credential to the header
// of each outgoing request.
//
// A credential is a fixed value, or a [Token] from a [TokenSource]. Use a fixed
// value, such as an API key, when the credential is constant for the lifetime
// of the client. Use a [TokenSource] when the credential expires or changes.
//
// The middleware gets a token from its source for each request. Wrap the source
// with [ReuseTokenSource] to keep each token until it expires:
//
//	source := auth.ReuseTokenSource(auth.TokenSourceFunc(fetchToken))
//	client := httpclient.NewClient(auth.BearerTokenSource(source))
package auth
