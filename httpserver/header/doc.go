// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package header provides [net/http] middleware that controls the header
// fields of a response.
//
// This package controls writing at two different stages:
//
//   - At Middleware-execution time; this will control updating the header in its
//     current state in the middleware chain, but a later middleware or the
//     final handler may overwrite it.
//
//   - At Response-Write time; this will control updating the header right before
//     it is written to the client, so it cannot be changed by later middleware
//     or the final handler.
//
// Middleware also is broken into three preset categories:
//
//   - Writing, which just does a blanket set operation, overwriting anything
//     that may already be in the headers
//
//   - Appending, which adds additional data to the existing header -- even if
//     it already exists
//
//   - Deleting, which removes the specific headers from the response.
package header
