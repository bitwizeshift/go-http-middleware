// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package dispatch provides [http.Handler] implementations that compose with
// the base Middleware definitions to make it possible to dispatch to 1 of N
// possible handlers based on the route. This package effectively provides
// routers for semantically appropriate routes.
//
// This package makes it easy to write complicated routing formations for
// returning independent output based on the incoming request.
package dispatch
