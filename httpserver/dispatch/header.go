// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package dispatch

import (
	"net/http"
	"strings"
)

// HeaderValueHandler pairs a field value with a handler for [ByHeader].
type HeaderValueHandler struct {
	Value   string
	Handler http.Handler
}

// HeaderValue registers a single field value.
func HeaderValue(value string, handler http.Handler) HeaderValueHandler {
	return HeaderValueHandler{Value: value, Handler: handler}
}

// HeaderValueFunc is [HeaderValue] for a handler function.
func HeaderValueFunc(value string, handler http.HandlerFunc) HeaderValueHandler {
	if handler == nil {
		return HeaderValue(value, nil)
	}
	return HeaderValue(value, handler)
}

// ByHeader returns an [http.Handler] that dispatches to the appropriate
// [HeaderValueHandler] based on the value of of the named request header.
//
// Values are compared case-and-whitespace-insensitively. Commas are literal.
// If duplicate registrations occur, the last registration wins.
//
// If the header value is missing, repeated, malformed, or unsupported -- the
// returned handler will respond with 404 [http.StatusNotFound].
func ByHeader(field string, headers ...HeaderValueHandler) http.Handler {
	field = http.CanonicalHeaderKey(field)
	routes := make(map[string]http.Handler, len(headers))
	for _, header := range headers {
		routes[strings.Trim(header.Value, " \t")] = header.Handler
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Vary", field)
		values := r.Header.Values(field)
		if len(values) == 1 {
			if handler := routes[strings.Trim(values[0], " \t")]; handler != nil {
				handler.ServeHTTP(w, r)
				return
			}
		}
		http.NotFound(w, r)
	})
}
