// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package cors

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/bitwizeshift/go-http-middleware/httpserver"
)

// The header fields of the protocol, from the Fetch standard.

const (
	headerOrigin         = "Origin"
	headerRequestMethod  = "Access-Control-Request-Method"
	headerRequestHeaders = "Access-Control-Request-Headers"

	headerAllowOrigin      = "Access-Control-Allow-Origin"
	headerAllowMethods     = "Access-Control-Allow-Methods"
	headerAllowHeaders     = "Access-Control-Allow-Headers"
	headerAllowCredentials = "Access-Control-Allow-Credentials"
	headerExposeHeaders    = "Access-Control-Expose-Headers"
	headerMaxAge           = "Access-Control-Max-Age"

	headerVary = "Vary"
)

// Allow returns a [httpserver.Middleware] that applies policy.
//
// It sends [net/http.StatusNoContent] to a preflight request, and does not
// forward it. It forwards each other request. It forwards a request from an
// origin that policy refuses, and writes no Access-Control-Allow-Origin. The
// browser then withholds that response from the script.
func Allow(policy Policy) httpserver.Middleware {
	return httpserver.MiddlewareFunc(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if policy.isPreflight(r) {
				policy.writePreflight(w.Header(), r)
				w.WriteHeader(http.StatusNoContent)
				return
			}

			policy.writeResponse(w.Header(), r)

			next.ServeHTTP(w, r)
		})
	})
}

// isPreflight reports whether r is a preflight request, which is an OPTIONS
// request that names the method it asks for.
func (Policy) isPreflight(r *http.Request) bool {
	return r.Method == http.MethodOptions && r.Header.Get(headerRequestMethod) != ""
}

// writeResponse writes the fields of a request that is not a preflight.
func (p Policy) writeResponse(header http.Header, r *http.Request) {
	header.Add(headerVary, headerOrigin)

	origin := r.Header.Get(headerOrigin)
	if !p.admits(origin) {
		return
	}

	header.Set(headerAllowOrigin, p.allowOrigin(origin))
	p.writeCredentials(header)
	p.writeList(header, headerExposeHeaders, p.Expose)
}

// writePreflight writes the fields of a preflight request. The response varies
// on each field the browser sent, so that a cache holds one entry per question.
func (p Policy) writePreflight(header http.Header, r *http.Request) {
	header.Add(headerVary, headerOrigin)
	header.Add(headerVary, headerRequestMethod)
	header.Add(headerVary, headerRequestHeaders)

	origin := r.Header.Get(headerOrigin)
	if !p.admits(origin) {
		return
	}

	header.Set(headerAllowOrigin, p.allowOrigin(origin))
	p.writeCredentials(header)
	p.writeList(header, headerAllowMethods, p.Methods)
	p.writeList(header, headerAllowHeaders, p.Headers)
	if p.MaxAge >= time.Second {
		header.Set(headerMaxAge, strconv.FormatInt(int64(p.MaxAge/time.Second), 10))
	}
}

// writeCredentials writes Access-Control-Allow-Credentials. The field carries
// only the value "true", so a policy that withholds credentials writes nothing.
func (p Policy) writeCredentials(header http.Header) {
	if p.Credentials {
		header.Set(headerAllowCredentials, "true")
	}
}

// writeList writes values as one comma-separated field, and writes nothing for
// an empty values.
func (Policy) writeList(header http.Header, name string, values []string) {
	if len(values) > 0 {
		header.Set(name, strings.Join(values, ", "))
	}
}
