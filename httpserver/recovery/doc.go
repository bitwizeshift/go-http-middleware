// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package recovery provides middleware for recovering from critical errors in
// HTTP handlers.
//
// Currently, this only provides a Middleware mechanism for correcting
// panics in HTTP handlers and returning a 500 Internal Server Error response.
package recovery
