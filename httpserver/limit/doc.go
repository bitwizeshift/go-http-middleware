// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package limit provides [net/http] middleware that simplifies adding
// request-limiting in [net/http.Server] handlers.
//
// There are various forms of request-limits provided in this package,
// including:
//
//   - Timeout limits, to ensure that server-side requests don't take too long
//     to run
//   - Concurrency limits, to ensure that the server doesn't accept too many
//     concurrent connections
//   - Body-size events, to ensure that the server does not accept requests that
//     are too large
//
// Most prominently, the subpackage [github.com/bitwizeshift/go-http-middleware/httpserver/limit/rate]
// enables a fully-featured _rate limiting_ implementation. See that package for
// more comprehensive documentation. Rate limits are defined by the [Requests]
// middleware.
package limit
