// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package httpdefault provides functions that return default-values of
// HTTP clients and transports. This package primarily exists to fill a gap in
// the Go specification, where the [http.DefaultClient] and
// [http.DefaultTransport] may unintentionally get modified by users trying to
// tweak settings in their own copy of a client. The functions provide
// unique/unshared instances using a sensible default.
package httpdefault
