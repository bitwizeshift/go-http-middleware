// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package httpclient

import (
	"net/http"
	"slices"

	"github.com/bitwizeshift/go-http-middleware/internal/httpdefault"
)

// Middleware is the primary mechanism used to chain adapter objects around
// [http.RoundTripper] instances.
//
// Middleware instances are logically just the Adapter or Strategy pattern
// applied in a consistent way. This makes it easy to create adapters that
// provide a slice of client functionality in a reusable and composable way.
type Middleware interface {
	// Chain takes the next [http.RoundTripper] to invoke in the chain, and
	// returns a new [http.RoundTripper] that wraps the next round tripper with
	// additional functionality.
	Chain(next http.RoundTripper) http.RoundTripper
}

// MiddlewareFunc is a function type that implements the Middleware interface.
type MiddlewareFunc func(next http.RoundTripper) http.RoundTripper

// Chain allows a MiddlewareFunc to be used as a Middleware. It takes an
// [http.RoundTripper] as input and returns a new [http.RoundTripper] that wraps
// the original round tripper with additional functionality.
func (m MiddlewareFunc) Chain(next http.RoundTripper) http.RoundTripper {
	return m(next)
}

var _ Middleware = MiddlewareFunc(nil)

// RoundTripperFunc is an [http.RoundTripper] constructed from a simple func.
type RoundTripperFunc func(r *http.Request) (*http.Response, error)

// RoundTrip implements [http.RoundTripper]'s contract by calling the func.
func (rtf RoundTripperFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return rtf(r)
}

var _ http.RoundTripper = (*RoundTripperFunc)(nil)

// NewClient constructs a new [http.Client] using the provided middleware in the
// order they were provided constructed into the Transport. The underlying
// transport is a new, unshared [http.DefaultTransport] with keep-alives
// disabled.
//
// Middleware will execute in the order provided. This means for:
//
//	NewClient(m1, m2, m3)
//
// The middleware will execute m1 -> m2 -> m3 -> [http.Transport]
func NewClient(middlewares ...Middleware) *http.Client {
	return Chain(httpdefault.Client(), middlewares...)
}

// Chain wraps the Transport of client with the provided middleware in the
// order they were provided, sets the result as the Transport of client, and
// returns client.
//
// A client with a nil Transport starts the chain from a new, unshared
// [http.DefaultTransport] with keep-alives disabled.
//
// Middleware will execute in the order provided. This means for:
//
//	Chain(client, m1, m2, m3)
//
// The middleware will execute m1 -> m2 -> m3 -> client.Transport
func Chain(client *http.Client, middlewares ...Middleware) *http.Client {
	if client == nil {
		panic("nil client")
	}
	root := client.Transport
	if root == nil {
		root = httpdefault.Transport()
	}
	for _, middleware := range slices.Backward(middlewares) {
		root = middleware.Chain(root)
	}
	client.Transport = root
	return client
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
	return MiddlewareFunc(func(next http.RoundTripper) http.RoundTripper {
		for _, middleware := range slices.Backward(middlewares) {
			next = middleware.Chain(next)
		}
		return next
	})
}
