// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package fingerprint provides [net/http] middleware that identifies the client
// of a request from a selection of request attributes, and carries that
// identity in the request context.
//
// Fingerprinting is computed through [Fingerprinter] objects. This package only
// provides a [SHA256] fingerprinter that reads a sequence of [Source] data to
// produce a fingerprint.
//
// The provided middleware stores the computed fingerprint within the requests
// context for later middleware to access.
package fingerprint
