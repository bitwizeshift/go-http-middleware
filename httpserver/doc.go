// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package httpserver provides composable [net/http] server middleware.
//
// The [Middleware] concept is effectively a chain of [net/http.Handler]
// transformaations, where each handler does some transformation/operation and
// calls the next. This empowers users to combine and compose handlers into a
// powerful and flexible HTTP server.
//
// This makes it possible to standardize functional behaviors, like:
//
// - Collecting telemetry (logging, tracing, etc)
// - Handling authentication and authorization
// - Managing content encodings
// - Caching results
// - Rate limiting
// - etc.
//
// # Middleware
//
// The key part of this library is the [Middleware] abstraction. This is,
// conceptually, just a wrapper of `func(http.Handler) http.Handler`. In fact,
// you can use [MiddlewareFunc] for literally just that.
//
// Middleware is typically defined as small, bite-size single-responsibility
// composable pieces. If you have a repeat part of decision you find yourself
// regularly doing in an http.Handler, chances are that middleware is the
// right strategy to resolve this.
package httpserver
