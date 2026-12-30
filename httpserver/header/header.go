// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package header

import (
	"net/http"
	"slices"
	"time"

	"github.com/bitwizeshift/go-http-middleware/httpserver"
)

// Set returns a [httpserver.Middleware] that writes each field of headers into
// the response. It writes the fields before the next handler runs, and replaces
// a field that the response carries. The next handler can replace a field that
// Set writes.
func Set(headers http.Header) httpserver.Middleware {
	return before(setAll(canonical(headers)))
}

// Add returns a [httpserver.Middleware] that appends each value of headers to
// the response, and keeps a value that the response carries. It appends the
// values before the next handler runs.
func Add(headers http.Header) httpserver.Middleware {
	return before(addAll(canonical(headers)))
}

// Default returns a [httpserver.Middleware] that writes each field of headers
// that the response does not carry. It writes the fields before the next
// handler runs.
func Default(headers http.Header) httpserver.Middleware {
	return before(defaultAll(canonical(headers)))
}

// Remove returns a [httpserver.Middleware] that deletes each named field before
// the next handler runs. The next handler can write the field again.
func Remove(names ...string) httpserver.Middleware {
	return before(deleteAll(canonicalNames(names)))
}

// Enforce returns a [httpserver.Middleware] that writes each field of headers
// when the response header is written. The field holds the value in headers
// whatever the next handler writes.
func Enforce(headers http.Header) httpserver.Middleware {
	return atWrite(setAll(canonical(headers)))
}

// RemoveAll returns a [httpserver.Middleware] that deletes each named field
// when the response header is written. The field is absent whatever the next
// handler writes.
func RemoveAll(names ...string) httpserver.Middleware {
	return atWrite(deleteAll(canonicalNames(names)))
}

// Merge returns one [net/http.Header] that holds each field of headers. A later
// field replaces an earlier field with the same name.
func Merge(headers ...http.Header) http.Header {
	merged := make(http.Header)
	for _, header := range headers {
		for name, values := range header {
			merged[http.CanonicalHeaderKey(name)] = slices.Clone(values)
		}
	}
	return merged
}

// mutation changes the header fields of a response. The field names it receives
// are canonical.
type mutation func(header http.Header)

// setAll returns a [mutation] that replaces each field of headers.
func setAll(headers http.Header) mutation {
	return func(header http.Header) {
		for name, values := range headers {
			header[name] = slices.Clone(values)
		}
	}
}

// addAll returns a [mutation] that appends each value of headers.
func addAll(headers http.Header) mutation {
	return func(header http.Header) {
		for name, values := range headers {
			header[name] = append(header[name], values...)
		}
	}
}

// defaultAll returns a [mutation] that writes each field of headers that the
// response does not carry.
func defaultAll(headers http.Header) mutation {
	return func(header http.Header) {
		for name, values := range headers {
			if _, ok := header[name]; !ok {
				header[name] = slices.Clone(values)
			}
		}
	}
}

// deleteAll returns a [mutation] that deletes each named field.
func deleteAll(names []string) mutation {
	return func(header http.Header) {
		for _, name := range names {
			delete(header, name)
		}
	}
}

// before returns a [httpserver.Middleware] that applies change to the response
// header before the next handler runs.
func before(change mutation) httpserver.Middleware {
	return httpserver.MiddlewareFunc(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			change(w.Header())

			next.ServeHTTP(w, r)
		})
	})
}

// atWrite returns a [httpserver.Middleware] that applies change to the response
// header when the header is written. It applies change after the next handler
// returns if the handler wrote no response.
func atWrite(change mutation) httpserver.Middleware {
	return httpserver.MiddlewareFunc(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			writer := newWriter(w, change)
			defer writer.apply()

			next.ServeHTTP(writer, r)
		})
	})
}

// canonical returns a copy of headers whose field names are canonical, so that
// a [mutation] can write the map directly.
func canonical(headers http.Header) http.Header {
	out := make(http.Header, len(headers))
	for name, values := range headers {
		out[http.CanonicalHeaderKey(name)] = slices.Clone(values)
	}
	return out
}

// canonicalNames returns a copy of names in canonical form.
func canonicalNames(names []string) []string {
	out := make([]string, 0, len(names))
	for _, name := range names {
		out = append(out, http.CanonicalHeaderKey(name))
	}
	return out
}

// seconds returns d in whole seconds, and returns zero for a d below one
// second.
func seconds(d time.Duration) int64 {
	return max(int64(d/time.Second), 0)
}
