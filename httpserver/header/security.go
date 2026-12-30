// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package header

import (
	"net/http"
	"strconv"
	"time"
)

// Security returns the fields that hold for each transport:
// X-Content-Type-Options, X-Frame-Options, and Referrer-Policy.
func Security() http.Header {
	header := make(http.Header, 3)
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("X-Frame-Options", "DENY")
	header.Set("Referrer-Policy", "no-referrer")
	return header
}

// HSTS returns the Strict-Transport-Security field for d, truncated to whole
// seconds. It includes the subdomains of the host if subdomains is true.
//
// HSTS is HTTP Strict Transport Security, from RFC 6797. A browser that reads
// the field reaches the host over HTTPS alone until d passes.
func HSTS(d time.Duration, subdomains bool) http.Header {
	value := "max-age=" + strconv.FormatInt(seconds(d), 10)
	if subdomains {
		value += "; includeSubDomains"
	}

	header := make(http.Header, 1)
	header.Set("Strict-Transport-Security", value)
	return header
}
