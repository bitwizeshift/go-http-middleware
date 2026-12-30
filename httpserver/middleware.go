// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package httpserver

import (
	"net/http"
	"slices"
)

// Middleware is the primary mechanism used to chain adapter objects around
// [http.Handler] instances.
//
// Middleware instances are logically just the Adapter or Strategy pattern
// applied in a consistent way. This makes it really easy to create
// adapters that provide a slice of functionality in a reusable and composable
// way.
type Middleware interface {
	// Chain takes the next [http.Handler] to invoke in the chain, and
	// returns a new [http.Handler] that wraps the next handler with additional
	// functionality.
	Chain(next http.Handler) http.Handler
}

// MiddlewareFunc is a function type that implements the Middleware interface.
type MiddlewareFunc func(next http.Handler) http.Handler

// Chain allows a MiddlewareFunc to be used as a Middleware. It takes an
// `http.Handler` as input and returns a new `http.Handler` that wraps the
// original handler with additional functionality.
func (f MiddlewareFunc) Chain(next http.Handler) http.Handler {
	return f(next)
}

// Chain takes a root `http.Handler` and a variadic list of `Middleware` and
// returns a new `http.Handler` that wraps the root handler with the provided
// middleware in the order they were provided.
//
// Middleware will execute in the order provided. This means for:
//
//	Chain(root, m1, m2, m3)
//
// The middleware will execute m1 -> m2 -> m3 -> root
func Chain(root http.Handler, middlewares ...Middleware) http.Handler {
	for _, middleware := range slices.Backward(middlewares) {
		root = middleware.Chain(root)
	}
	return root
}

// Group returns a [Middleware] that combines the provided middlewares into a
// single middleware.
//
// Behaviorally, the following two expressions are equivalent:
//
//	Chain(root, m1, m2, m3)
//	Chain(root, Group(m1, m2, m3))
//
// The purpose of this utility is to make it easier to combine and ship
// a single middleware that can be applied to multiple server handlers.
// The order of the middlewares is preserved, following the same order as
// [Chain].
func Group(middlewares ...Middleware) Middleware {
	return MiddlewareFunc(func(next http.Handler) http.Handler {
		return Chain(next, middlewares...)
	})
}
