// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package encoding provides [net/http] middleware that manages the
// Content-Encoding of a request in a standardized/reusable way.
//
// This is providerd through two key abstraction points:
//
//   - The [RequestDecoder], which decodes an http.Request's 'Body' field and
//     transforms it for the next handler in the chain. This enables easy
//     decompression of the request body so the caller sees the data unencoded.
//   - The [ResponseEncoder], which encodes data written to an
//     http.ResponseWriter so that it's automatically in the correct encoding.
//
// These abstractions get built into a simple [Encoding] that can be provided to
// middleware for both encoding requests and decoding responses.
// The middleware handles the negotiation of the appropriate content type by
// reading the "Accept-Encoding" header of the request.
//
// # Encoding
//
// [Encoding] objects bind the name of the Accept-Encoding value with the actual
// logic of encoding and decoding. Implementations can be one-sided, supporting
// only encoding but not decoding or vice-versa. This makes it possible, for
// example, to have a server to accept a format that it is not allowed to
// respond with.
//
// This package only provides implementations for things in the standard library.
// For more complex encodings like zstd or brotli, users will need to provide
// their own.
package encoding
