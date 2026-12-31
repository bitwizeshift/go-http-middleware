// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package dispatch

import (
	"net"
	"net/http"
	"strings"
)

// HostHandler pairs a host with a handler for [ByHost].
type HostHandler struct {
	Host    string
	Handler http.Handler
}

// Host registers a host with an optional port.
func Host(host string, handler http.Handler) HostHandler {
	return HostHandler{Host: host, Handler: handler}
}

// HostFunc is [Host] for a handler function.
func HostFunc(host string, handler http.HandlerFunc) HostHandler {
	if handler == nil {
		return Host(host, nil)
	}
	return Host(host, handler)
}

// ByHost returns an [http.Handler] that dispatches to the appropriate
// [HostHandler] based on the host of the request.
//
// This will first try the host with its port, then the host name alone. Names
// are case-insensitive and a trailing dot is optional.
// If duplicate registrations occur, the last registration wins.
// If the host is not one of the specified ones, the returned handler will
// respond with a 404 [http.StatusNotFound].
func ByHost(headers ...HostHandler) http.Handler {
	routes := make(map[string]http.Handler, len(headers))
	for _, route := range headers {
		host, port := splitHost(route.Host)
		if port != "" {
			host = net.JoinHostPort(host, port)
		}
		routes[host] = route.Handler
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, port := splitHost(r.Host)
		if port != "" {
			if handler := routes[net.JoinHostPort(host, port)]; handler != nil {
				handler.ServeHTTP(w, r)
				return
			}
		}
		if handler := routes[host]; handler != nil {
			handler.ServeHTTP(w, r)
			return
		}
		http.NotFound(w, r)
	})
}

func splitHost(value string) (host, port string) {
	host, port, err := net.SplitHostPort(value)
	if err != nil {
		host = value
		if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
			host = host[1 : len(host)-1]
		}
	}
	return strings.ToLower(strings.TrimSuffix(host, ".")), port
}
