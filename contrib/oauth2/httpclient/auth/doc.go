// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package auth provides OAuth 2.0 authentication for the
// [github.com/bitwizeshift/go-http-middleware/httpclient] package.
//
// The package connects the token sources of [golang.org/x/oauth2] to a client
// middleware chain. Any [golang.org/x/oauth2.TokenSource] can supply the access
// tokens, so the choice of OAuth flow is independent of the client.
package auth
