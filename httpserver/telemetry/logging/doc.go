// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package logging provides middleware for recording logging telemetry from
// [net/http.Handler] objects.
//
// Logging can be enabled at two different stages:
//
//  1. [LogRequest] provides middleware for logging at the *start* of a request,
//     before any real work is done. This only provides log information about
//     the incoming [net/http.Request].
//
//  2. [LogResponse] provides middleware for logging at the *end* of a request,
//     after the server has done the work. This is able to provide more log
//     information than [LogRequest] does, since it can log the [net/http.Request],
//     a partially-populated [net/http.Response], and the [time.Duration] latency
//     for how long the handler took to operate.
//
// Note: for more complex telemetry, see the sibling packages of the
// [github.com/bitwizeshift/go-http-middleware/httpserver/telemetry] parent
// package.
package logging
