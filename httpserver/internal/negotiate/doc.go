// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package negotiate provides negotiation logic for selecting the appropriate
// response value for header fields like "Accept" and "Accept-Language".
// Selection comes in the form of [Matcher] objects that identify the
// appropriate value from a list of candidates.
package negotiate
