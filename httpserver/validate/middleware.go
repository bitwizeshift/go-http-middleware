// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"mime"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/bitwizeshift/go-http-middleware/httpserver"
)

// PrintablePath returns an [httpserver.Middleware] that validates that the
// requested path is a path containing only printable/visible unicode
// characters.
//
// On invalid UTF-8, or characters that [unicode.IsPrint] decides are not
// printable, the handler will write a 400 [http.StatusBadRequest] back.
func PrintablePath() httpserver.Middleware {
	return httpserver.MiddlewareFunc(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			contains := strings.ContainsFunc(r.URL.Path, func(c rune) bool {
				return !unicode.IsPrint(c)
			})

			if contains || !utf8.ValidString(r.URL.Path) {
				respond(w, http.StatusBadRequest)
				return
			}
			next.ServeHTTP(w, r)
		})
	})
}

// ContentType validates that the request is one of the specified content types.
//
// On an invalid or unspecified, Content-Type header, the handler will write
// will write a 415 [http.StatusUnsupportedMediaType] back.
// An empty contentTypes is considered a server misconfiguration. Middleware
// that does not configure this will always error with a 500
// [http.StatusInternalServerError] until it is configured.
func ContentType(contentTypes ...string) httpserver.Middleware {
	// mime.ParseMediaType always converts things to lowercase, trimming
	// whitespace. We need to normalize these content types first.
	allowed := make([]string, 0, len(contentTypes))
	for _, contentType := range contentTypes {
		allowed = append(allowed, strings.TrimSpace(strings.ToLower(contentType)))
	}

	return httpserver.MiddlewareFunc(func(next http.Handler) http.Handler {
		if len(contentTypes) == 0 {
			return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				respond(w, http.StatusInternalServerError)
			})
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			values := r.Header.Values("Content-Type")
			if len(values) != 1 {
				respond(w, http.StatusUnsupportedMediaType)
				return
			}

			mediaType, _, err := mime.ParseMediaType(values[0])
			if err != nil || !slices.Contains(allowed, mediaType) {
				respond(w, http.StatusUnsupportedMediaType)
				return
			}

			next.ServeHTTP(w, r)
		})
	})
}

// QuerySyntax returns [httpserver.Middleware] that responds with HTTP 400
// [http.StatusBadRequest] if any query parameter cannot be parsed properly from
// a request with [url.ParseQuery].
//
// This is primarily intended for "strict" servers that want correctness in the
// parameter matching, since by default Go will drop invalid parameters and
// require that the [http.Handler] catch this.
func QuerySyntax() httpserver.Middleware {
	return httpserver.MiddlewareFunc(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if _, err := url.ParseQuery(r.URL.RawQuery); err != nil {
				respond(w, http.StatusBadRequest)
				return
			}
			next.ServeHTTP(w, r)
		})
	})
}

func respond(w http.ResponseWriter, code int) {
	http.Error(w, http.StatusText(code), code)
}
