// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package ratetest provides stub test doubles for the abstractions in the
// [github.com/bitwizeshift/go-http-middleware/httpserver/limit/rate] package.
//
// Like the underlying rate package, the doubles cover the same 4 interface
// abstractions: Counters, BucketStores, Limiters, and Headers.
package ratetest
