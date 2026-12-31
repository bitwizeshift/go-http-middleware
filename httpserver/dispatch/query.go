// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package dispatch

import (
	"net/http"
	"net/url"
)

// QueryValueHandler pairs a query parameter value with a handler for [ByQuery].
type QueryValueHandler struct {
	Value   string
	Handler http.Handler
}

// QueryValue registers a single query parameter value.
func QueryValue(value string, handler http.Handler) QueryValueHandler {
	return QueryValueHandler{
		Value:   value,
		Handler: handler,
	}
}

// QueryValueFunc is [QueryValue] for a handler function.
func QueryValueFunc(value string, handler http.HandlerFunc) QueryValueHandler {
	if handler == nil {
		return QueryValue(value, nil)
	}
	return QueryValue(value, handler)
}

// ByQuery returns an [http.Handler] that dispatches on the value of
// the specified query parameter.
//
// Parameter names and values are case-sensitive.
// If duplicate registrations occur, the last registration wins.
// If the parameter is missing or unsupported, the returned handler will
// respond with a 404 [http.StatusNotFound].
// If the query is malformed or has repeated values for the specified parameter,
// the handler will respond with a 400 [http.StatusBadRequest].
func ByQuery(parameter string, handlers ...QueryValueHandler) http.Handler {
	routes := make(map[string]http.Handler, len(handlers))
	for _, h := range handlers {
		if h.Handler != nil {
			routes[h.Value] = h.Handler
		}
	}

	if len(routes) == 0 {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			respond(w, http.StatusInternalServerError)
		})
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query, err := url.ParseQuery(r.URL.RawQuery)
		if err != nil {
			respond(w, http.StatusBadRequest)
			return
		}

		values := query[parameter]
		if len(values) > 1 {
			respond(w, http.StatusBadRequest)
			return
		}

		if len(values) == 1 {
			if handler := routes[values[0]]; handler != nil {
				handler.ServeHTTP(w, r)
				return
			}
		}

		http.NotFound(w, r)
	})
}
