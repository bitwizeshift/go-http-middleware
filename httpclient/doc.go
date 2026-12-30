// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package httpclient provides composable [net/http] client middleware.
//
// The [Middleware] concept is effectively a chain of [net/http.RoundTripper]
// transformations, where each round-tripper does some transformation/operation
// and calls into the next one in the chain. This empowers users to combine and
// compose round-trippers into a powerful and flexible HTTP client.
//
// This makes it possible to standardize functional behaviors, like:
//
// - Logging on HTTP requests in the client code
// - Handling auth tokens
// - Managing content encodings
// - Caching results in the client to avoid repeat round-trips
// - Retrying connections on failure
// - etc.
//
// # Middleware
//
// The key part of this library is the [Middleware] abstraction. This is,
// conceptually, just a wrapper of `func(http.RoundTripper) http.RoundTripper`.
// In fact, you can use [MiddlewareFunc] for literally just that.
//
// Middleware is typically defined as small, bite-size single-responsibility
// composable pieces. If you have a repeat part of decision you find yourself
// regularly doing in an http.Middleware, chances are that middleware is the
// right strategy to resolve this.
package httpclient
