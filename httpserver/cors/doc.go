// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package cors provides [net/http] middleware for Cross-Origin Resource
// Sharing, the protocol a browser uses to decide whether a script on one origin
// can read a response from another.
//
// CORS can be configured through [Policy] objects, and gated with the
// [Allow] middleware object.
package cors
