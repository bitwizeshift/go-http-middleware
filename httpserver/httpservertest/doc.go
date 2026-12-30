// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package httpservertest provides test doubles and helperss for testing any
// middleware code authored for the
// [github.com/bitwizeshift/go-http-middleware/httpserver] package.
//
// The contents of this test package aim to help testing any form of middlware,
// and this is done by providing:
//
//   - Test-specific middleware to trigger behaviors commonly found in middleware
//     authoring. This may include flushing responses, signaling specific response
//     headersm etc.
//   - Test-specific handlers with predictable behavior to serve as the `next`
//     handler in middleware tests.
//   - Utilities for parsing/handling specific common headers needed in tests
//   - etc.
package httpservertest
