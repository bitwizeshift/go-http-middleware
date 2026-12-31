// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package dispatch

import "net/http"

// TenantHandler pairs a key with a handler for [By].
type TenantHandler[K comparable] struct {
	Tenant  K
	Handler http.Handler
}

// Tenant registers a key returned by a request selector.
func Tenant[K comparable](key K, handler http.Handler) TenantHandler[K] {
	return TenantHandler[K]{Tenant: key, Handler: handler}
}

// TenantFunc is [Tenant] for a handler function.
func TenantFunc[K comparable](key K, handler http.HandlerFunc) TenantHandler[K] {
	if handler == nil {
		return Tenant(key, nil)
	}
	return Tenant(key, handler)
}

// By returns an [http.Handler] that routes which [TenantHandler] to use based
// on the result of the specified selector.
//
// A nil selector or missing key will uses fallback.
// If fallback is nil, the returned handler will respond with
// 404 [http.StatusNotFound]
func By[K comparable](
	selector func(*http.Request) K,
	fallback http.Handler,
	handlers ...TenantHandler[K],
) http.Handler {
	if fallback == nil {
		fallback = http.NotFoundHandler()
	}
	if selector == nil {
		return fallback
	}
	routes := make(map[K]http.Handler, len(handlers))
	for _, route := range handlers {
		if route.Handler != nil && routes[route.Tenant] == nil {
			routes[route.Tenant] = route.Handler
		}
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler := routes[selector(r)]
		if handler == nil {
			handler = fallback
		}
		handler.ServeHTTP(w, r)
	})
}
