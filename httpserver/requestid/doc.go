// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package requestid provides middleware for generating and correlating
// request IDs within an incoming request.
//
// Request IDs are configurable as [Generator]s, which this package provides
// a few defaults, ranging from UUID (v4 or v7) to cryptographically random
// strings with an alphanumeric alphabet.
package requestid
