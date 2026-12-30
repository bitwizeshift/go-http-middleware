// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package httpclienttest provides test doubles and helpers for tests of
// [github.com/bitwizeshift/go-http-middleware/httpclient] middleware package.
//
// The contents of this test package aim to help testing any form of middlware,
// and this is done by providing:
//
//   - Test-specific middleware to trigger behaviors commonly found in middleware
//     authoring.
//   - Test-specific round-tripper with predictable behavior to serve as the
//     `next` round-tripper in middleware tests.
//   - etc.
package httpclienttest
