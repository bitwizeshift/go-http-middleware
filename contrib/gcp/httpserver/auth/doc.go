// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package auth implements the abstractions of
// [github.com/bitwizeshift/go-http-middleware/httpserver/auth] for the
// authentication that Google Cloud products attach to a request.
//
// Two products are currently supported:
//
//   - Identity-Aware Proxy (IAP), which signs a JWT for the authenticated user
//     and attaches it to each request it forwards.
//
//   - API Gateway, which signs an ID token for its own service account, and
//     forwards the claims of the end user it authenticated.
package auth
