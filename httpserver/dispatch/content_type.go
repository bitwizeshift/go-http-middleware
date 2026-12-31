// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package dispatch

import (
	"mime"
	"net/http"
	"strings"
)

// ByContentType returns an [http.Handler] that dispatches to the appropriate
// [MediaTypeHandler] based on the request's "Content-Type".
//
// Content types are normalized before matching, which normalizes with respect
// to case. If duplicate registrations occur, the last registration wins.
//
// If the media-type is missing, repeated, malformed, or unsupported -- the
// returned handler will respond with 415 [http.StatusUnsupportedMediaType].
func ByContentType(representations ...MediaTypeHandler) http.Handler {
	routes := make(map[string]http.Handler, len(representations))
	for _, rep := range representations {
		if rep.Handler != nil {
			key := strings.TrimSpace(strings.ToLower(rep.MediaType))
			routes[key] = rep.Handler
		}
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		values := r.Header.Values("Content-Type")
		if len(values) != 1 {
			respond(w, http.StatusUnsupportedMediaType)
			return
		}

		mediaType, _, err := mime.ParseMediaType(values[0])
		handler := routes[mediaType]
		if err != nil || handler == nil {
			respond(w, http.StatusUnsupportedMediaType)
			return
		}

		handler.ServeHTTP(w, r)
	})
}

func respond(w http.ResponseWriter, code int) {
	http.Error(w, http.StatusText(code), code)
}
