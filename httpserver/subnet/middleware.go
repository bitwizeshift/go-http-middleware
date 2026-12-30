// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package subnet

import (
	"net/http"
	"net/netip"

	"github.com/bitwizeshift/go-http-middleware/httpserver"
)

// forwardWithin and forwardOutside select the side of the prefixes that a gate
// forwards.
const (
	forwardWithin  = true
	forwardOutside = false
)

// Allow returns a [httpserver.Middleware] that forwards a request whose client
// address, located by resolver, is within one of prefixes. It answers every
// other request with [net/http.StatusForbidden].
//
// It refuses a request whose address resolver cannot resolve, and refuses every
// request if prefixes is empty. A forwarded request carries the address in its
// context, which [AddrFrom] retrieves.
func Allow(resolver Resolver, prefixes ...netip.Prefix) httpserver.Middleware {
	return gate(resolver, prefixes, forwardWithin)
}

// Deny returns a [httpserver.Middleware] that answers a request whose client
// address, located by resolver, is within one of prefixes with
// [net/http.StatusForbidden]. It forwards every other request.
//
// It refuses a request whose address resolver cannot resolve, and forwards
// every request if prefixes is empty. A forwarded request carries the address
// in its context, which [AddrFrom] retrieves.
func Deny(resolver Resolver, prefixes ...netip.Prefix) httpserver.Middleware {
	return gate(resolver, prefixes, forwardOutside)
}

// gate returns a [httpserver.Middleware] that forwards a request whose client
// address is within prefixes if forward is [forwardWithin], and one whose
// address is outside prefixes if forward is [forwardOutside]. It refuses a
// request whose address cannot be resolved under either selection.
func gate(resolver Resolver, prefixes []netip.Prefix, forward bool) httpserver.Middleware {
	return httpserver.MiddlewareFunc(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			addr, err := resolver.ResolveAddr(r)
			if err != nil || contains(prefixes, addr) != forward {
				respond(w)
				return
			}

			next.ServeHTTP(w, r.WithContext(WithAddr(r.Context(), addr)))
		})
	})
}

// respond answers with the status text alone, which reports neither the
// prefixes nor the address.
func respond(w http.ResponseWriter) {
	http.Error(w, http.StatusText(http.StatusForbidden), http.StatusForbidden)
}
