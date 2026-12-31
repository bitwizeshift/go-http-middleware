// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package dispatch

import (
	"net/http"
	"slices"
)

// CaseHandler pairs a request predicate with a handler for [Switch].
type CaseHandler struct {
	Predicate func(*http.Request) bool
	Handler   http.Handler
}

// Case registers a handler for requests that satisfy predicate.
func Case(predicate func(*http.Request) bool, handler http.Handler) CaseHandler {
	return CaseHandler{Predicate: predicate, Handler: handler}
}

// CaseFunc is [Case] for a handler function.
func CaseFunc(predicate func(*http.Request) bool, handler http.HandlerFunc) CaseHandler {
	if handler == nil {
		return Case(predicate, nil)
	}
	return Case(predicate, handler)
}

// Switch returns an [http.Handler] that evaluates predicates in order and calls
// the first matching handler.
// If none matches, it calls defaultHandler.
//
// A nil predicate never matches.
func Switch(defaultHandler http.Handler, cases ...CaseHandler) http.Handler {
	cases = slices.Clone(cases)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler := defaultHandler
		for _, c := range cases {
			if c.Predicate != nil && c.Predicate(r) {
				handler = c.Handler
				break
			}
		}
		if handler != nil {
			handler.ServeHTTP(w, r)
		}
	})
}

// If returns an [http.Handler] that dispatches to then when predicate returns
// true and to otherwise when it returns false.
//
// A nil predicate is false. A nil handler does nothing.
func If(predicate func(*http.Request) bool, then, otherwise http.Handler) http.Handler {
	return Switch(otherwise, Case(predicate, then))
}
