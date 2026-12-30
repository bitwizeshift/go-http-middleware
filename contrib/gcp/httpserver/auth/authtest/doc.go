// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package authtest provides test doubles and fixtures for the
// [github.com/bitwizeshift/go-http-middleware/contrib/gcp/httpserver/auth]
// package.
//
// The doubles return verifiers and authenticators whose validation has a
// fixed outcome, so a handler behind the middleware can be tested without a
// Google-signed token. The fixtures build payloads and encoded user-info
// claims as the products send them.
package authtest
