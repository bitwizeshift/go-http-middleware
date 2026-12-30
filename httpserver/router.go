// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package httpserver

import "net/http"

// Router is a simple [http.Handler] router that dispatches requests to
// different handlers based on the request URL path.
//
// Common/shared middleware can be installed on the router, which will always
// be included before any route-specific middleware. This allows for common
// functionality to be applied to all routes, while still allowing for
// route-specific functionality to be applied as needed.
type Router struct {
	mux    *http.ServeMux
	shared []Middleware
}

// NewRouter returns a newly constructed [Router] using the shared
// middleware provided.
//
// The shared middleware will always execute as the first set of calls in the
// chain. This is the ideal place for things like authentication, filtering,
// logging, or other common functionality that should be applied to be defined.
func NewRouter(shared ...Middleware) *Router {
	return &Router{
		mux:    http.NewServeMux(),
		shared: shared,
	}
}

// Handle registers a new route with the router. The route is defined by the
// `pattern` parameter, which has the same semantics as [http.ServeMux.Handle].
//
// Any middleware provided will be applied to the router in addition to the
// shared middleware.
func (r *Router) Handle(pattern string, handler http.Handler, middlewares ...Middleware) {
	r.mux.Handle(pattern, Chain(handler, append(r.shared, middlewares...)...))
}

// HandleFunc registers a new route with the router. The route is defined by the
// `pattern` parameter, which has the same semantics as [http.ServeMux.Handle].
//
// Any middleware provided will be applied to the router in addition to the
// shared middleware.
func (r *Router) HandleFunc(pattern string, handler http.HandlerFunc, middlewares ...Middleware) {
	r.Handle(pattern, handler, middlewares...)
}

// ServeHTTP dispatches the request to the handler.
func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.mux.ServeHTTP(w, req)
}

var _ http.Handler = (*Router)(nil)

// Handler returns the handler that would be invoked for the specified
// request. See [http.ServeMux.Handler] for details about how the handler is
// determined.
func (r *Router) Handler(req *http.Request) (h http.Handler, pattern string) {
	return r.mux.Handler(req)
}
