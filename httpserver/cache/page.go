// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package cache

import (
	"cmp"
	"errors"
	"net/http"
	"time"

	"github.com/bitwizeshift/go-http-middleware/httpserver"
	"github.com/bitwizeshift/go-http-middleware/httpserver/requestkey"
)

// Page is a [httpserver.Middleware] that stores the response to a GET or
// HEAD request in a [Cache], and serves the stored response to later
// requests for the same key.
//
// All page responses that are met with a 2XX status code are cached for TTL
// time. On subsequent invocations of this middleware, the cached entry will be
// returned instead of forwarding the request onto the next handler. Any errors
// encountered when recovering a cache, or when generating a key will always
// forward the contents along to the next handler.
//
// Non-cacheable request types like POST or PUT are always forwarded to the next
// handler.
type Page struct {
	// Cache holds the pages.
	Cache Cache

	// TTL is the lifetime of a stored page. It must be positive.
	TTL time.Duration

	// Keyer names the page that a request asks for. It is [requestkey.URL] if
	// not specified.
	Keyer requestkey.Keyer

	// ErrorPolicy receives each error that Page encounters. It does nothing if
	// nil.
	ErrorPolicy ErrorPolicy
}

// Chain returns an [http.Handler] that applies p to each request before next.
func (p *Page) Chain(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !p.cacheable(r) {
			next.ServeHTTP(w, r)
			return
		}
		key, err := p.keyer().Key(r)
		if err != nil {
			p.policy().OnKeyError(r, err)
			next.ServeHTTP(w, r)
			return
		}
		if e, ok := p.load(r, key); ok {
			e.write(w)
			return
		}

		rec := newRecorder(w)
		next.ServeHTTP(rec, r)

		if rec.storable() {
			p.store(r, key, rec.entry())
		}
	})
}

// cacheable reports whether r is a request that Page serves from Cache.
func (p *Page) cacheable(r *http.Request) bool {
	return r.Method == http.MethodGet || r.Method == http.MethodHead
}

// load returns the stored page of key, and reports whether Cache holds one.
func (p *Page) load(r *http.Request, key string) (entry, bool) {
	b, err := p.Cache.Get(r.Context(), key)
	if errors.Is(err, ErrCacheMiss) {
		return entry{}, false
	}
	if err != nil {
		p.policy().OnGetError(r, err)
		return entry{}, false
	}
	e, err := decode(b)
	if err != nil {
		p.policy().OnGetError(r, err)
		return entry{}, false
	}
	return e, true
}

// store writes e to Cache under key for TTL.
func (p *Page) store(r *http.Request, key string, e entry) {
	b, err := e.encode()
	if err != nil {
		p.policy().OnSetError(r, err)
		return
	}
	if err := p.Cache.Set(r.Context(), key, b, p.TTL); err != nil {
		p.policy().OnSetError(r, err)
	}
}

func (p *Page) keyer() requestkey.Keyer {
	return cmp.Or(p.Keyer, requestkey.URL())
}

func (p *Page) policy() ErrorPolicy {
	return cmp.Or(p.ErrorPolicy, ErrorPolicy(noOpErrorPolicy{}))
}

var _ httpserver.Middleware = (*Page)(nil)
