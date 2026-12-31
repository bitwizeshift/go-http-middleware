// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package dispatch

import (
	"net/http"
	"slices"

	"github.com/bitwizeshift/go-http-middleware/httpserver/internal/negotiate"
)

// MediaTypeHandler pairs a media type with a handler for [ByContentType] or
// [ByAccept].
type MediaTypeHandler struct {
	MediaType string
	Handler   http.Handler
}

// MediaType registers a concrete media type, such as "application/json".
func MediaType(mediaType string, handler http.Handler) MediaTypeHandler {
	return MediaTypeHandler{MediaType: mediaType, Handler: handler}
}

// MediaTypeFunc is [MediaType] for a handler function.
func MediaTypeFunc(mediaType string, handler http.HandlerFunc) MediaTypeHandler {
	if handler == nil {
		return MediaType(mediaType, nil)
	}
	return MediaType(mediaType, handler)
}

// ByAccept returns an [http.Handler] that negotiates which
// [MediaTypeHandler] to use from the "Accept" header (RFC 9110, §12.5.1).
//
// The most specific matching range determines each offer's quality. The
// highest positive quality wins. Ties and an absent field favor registration
// order. Invalid offers and nil handlers are ignored.
//
// This handler will add "Accept" to "Vary" and set "Content-Type" before
// calling the selected handler.
//
// If no media-type is acceptable, the returned handler will respond with 406
// [http.StatusNotAcceptable].
func ByAccept(representations ...MediaTypeHandler) http.Handler {
	representations = slices.Clone(representations)
	offers := make([]string, len(representations))
	for i, offer := range representations {
		if offer.Handler != nil {
			offers[i] = offer.MediaType
		}
	}
	match := negotiate.MediaTypes(offers...)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Vary", "Accept")
		index, ok := match(r.Header.Values("Accept"))
		if !ok {
			respond(w, http.StatusNotAcceptable)
			return
		}
		selected := representations[index]
		w.Header().Set("Content-Type", selected.MediaType)
		selected.Handler.ServeHTTP(w, r)
	})
}
