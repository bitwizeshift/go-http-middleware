// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package dispatch

import (
	"net/http"
	"slices"

	"github.com/bitwizeshift/go-http-middleware/httpserver/internal/negotiate"
)

// LanguageHandler pairs a language tag with a handler for [ByAcceptLanguage].
type LanguageHandler struct {
	Language string
	Handler  http.Handler
}

// Language registers a language tag, such as "fr-CA".
func Language(tag string, handler http.Handler) LanguageHandler {
	return LanguageHandler{Language: tag, Handler: handler}
}

// LanguageFunc is [Language] for a handler function.
func LanguageFunc(tag string, handler http.HandlerFunc) LanguageHandler {
	if handler == nil {
		return Language(tag, nil)
	}
	return Language(tag, handler)
}

// ByAcceptLanguage returns an [http.Handler] that negotiates which
// [LanguageHandler] to use from the "Accept-Language" header.
//
// This handler will try explicit ranges by decreasing quality, preserving
// client order for ties. Lookup tries progressively less specific tags (fr-CA,
// then fr). A positive wildcard supplies a fallback in registration order. An
// absent field selects the first available language.
//
// This handler adds "Accept-Language" to "Vary" and sets "Content-Language"
// to the registered tag. Invalid ranges and nil handlers are ignored.
//
// If no language is acceptable, the returned handler will respond with 406
// [http.StatusNotAcceptable].
func ByAcceptLanguage(translations ...LanguageHandler) http.Handler {
	translations = slices.Clone(translations)
	offers := make([]string, len(translations))
	for i, offer := range translations {
		if offer.Handler != nil {
			offers[i] = offer.Language
		}
	}
	match := negotiate.Languages(offers...)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Vary", "Accept-Language")
		index, ok := match(r.Header.Values("Accept-Language"))
		if !ok {
			respond(w, http.StatusNotAcceptable)
			return
		}
		selected := translations[index]
		w.Header().Set("Content-Language", selected.Language)
		selected.Handler.ServeHTTP(w, r)
	})
}
