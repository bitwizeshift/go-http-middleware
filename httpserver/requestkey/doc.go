// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package requestkey provides utilities for generating unique keyes for a given
// [http.Request].
//
// There are a number of applications that require some form of stable keys from
// request:
//
//   - Identity/fingerprinting
//   - Cache-management
//   - Rate-limiting by request identity
//   - etc
//
// This package defines that core abstraction as a [Keyer], and provides a
// number of standard implementations of Keyers that will be shared across
// multiple other middleware packages.
package requestkey
