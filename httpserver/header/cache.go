// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package header

import (
	"net/http"
	"strconv"
	"time"
)

// NoCache returns the fields that direct a browser to store no copy of the
// response: Cache-Control, Pragma, and Expires.
func NoCache() http.Header {
	header := make(http.Header, 3)
	header.Set("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
	header.Set("Pragma", "no-cache")
	header.Set("Expires", "0")
	return header
}

// CacheFor returns the Cache-Control field that permits a shared cache to hold
// the response for d, truncated to whole seconds. A d below one second yields a
// max-age of zero.
func CacheFor(d time.Duration) http.Header {
	header := make(http.Header, 1)
	header.Set("Cache-Control", "public, max-age="+strconv.FormatInt(seconds(d), 10))
	return header
}
