// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package dispatch

import (
	"crypto/sha256"
	"encoding/binary"
	"math/bits"
	"math/rand/v2"
	"net/http"
	"sort"
	"sync/atomic"

	"github.com/bitwizeshift/go-http-middleware/httpserver/requestkey"
)

// WeightedHandler pairs a handler with its relative share of traffic for
// [Weighted] or [Sticky].
type WeightedHandler struct {
	Weight  int
	Handler http.Handler
}

// Weight registers a handler with the given relative weight.
func Weight(weight int, handler http.Handler) WeightedHandler {
	return WeightedHandler{Weight: weight, Handler: handler}
}

// WeightFunc is [Weight] for a handler function.
func WeightFunc(weight int, handler http.HandlerFunc) WeightedHandler {
	if handler == nil {
		return Weight(weight, nil)
	}
	return Weight(weight, handler)
}

// Weighted returns an [http.Handler] that chooses a handler independently
// for each request. Each handler's probability is its weight divided by the
// sum of the weights. For example, weights of 3 and 1 give the first handler
// a 75% chance of serving each request.
//
// The returned handler skips nil handlers and non-positive weights. If no
// handlers are available or the total weight overflows a uint64, it responds
// with 503 [http.StatusServiceUnavailable].
func Weighted(handlers ...WeightedHandler) http.Handler {
	routes := newWeightedRoutes(handlers)
	if routes.total == 0 {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			respond(w, http.StatusServiceUnavailable)
		})
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		slot := rand.Uint64N(routes.total)
		routes.pick(slot).ServeHTTP(w, r)
	})
}

// Sticky returns an [http.Handler] that assigns each distinct key from keyer
// to a handler in proportion to its weight. Requests with the same key go to
// the same handler across processes and restarts. Replicas must use the same
// configurations with an idempotent keyer for this to remain consistent for
// horizontal scaling.
//
// This uses the same weight rules as [Weighted]. A nil keyer or unavailable
// routes will return a handler that responds with
// 503 [http.StatusServiceUnavailable].
// If keyer returns an error or an empty key, the returned handler will respond
// with 403 [http.StatusForbidden].
func Sticky(keyer requestkey.Keyer, handlers ...WeightedHandler) http.Handler {
	routes := newWeightedRoutes(handlers)
	if keyer == nil || routes.total == 0 {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			respond(w, http.StatusServiceUnavailable)
		})
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key, err := keyer.Key(r)
		if err != nil || key == "" {
			respond(w, http.StatusForbidden)
			return
		}

		// Interpret the first 64 digest bits as a fraction of 2^64.
		// The high half of the product scales it into [0, total) and
		// preserves assignments when all weights scale by the same factor.
		sum := sha256.Sum256([]byte(key))
		slot, _ := bits.Mul64(binary.BigEndian.Uint64(sum[:]), routes.total)
		routes.pick(slot).ServeHTTP(w, r)
	})
}

type weightedRoutes struct {
	total  uint64
	routes []weightedRoute
}

type weightedRoute struct {
	end     uint64 // exclusive upper bound in registration order
	handler http.Handler
}

func newWeightedRoutes(handlers []WeightedHandler) weightedRoutes {
	table := weightedRoutes{routes: make([]weightedRoute, 0, len(handlers))}
	for _, h := range handlers {
		if h.Handler == nil || h.Weight <= 0 {
			continue
		}
		end, carry := bits.Add64(table.total, uint64(h.Weight), 0)
		if carry != 0 {
			return weightedRoutes{}
		}
		table.routes = append(table.routes, weightedRoute{end: end, handler: h.Handler})
		table.total = end
	}
	return table
}

func (r weightedRoutes) pick(slot uint64) http.Handler {
	i := sort.Search(len(r.routes), func(i int) bool {
		return slot < r.routes[i].end
	})
	return r.routes[i].handler
}

// RoundRobin returns an [http.Handler] which sends successive requests to each
// non-nil handler in order, looping once it reaches the end.
//
// The returned handler is safe for concurrent requests and will not block.
// If no handlers are available, it responds with 503
// [http.StatusServiceUnavailable].
func RoundRobin(handlers ...http.Handler) http.Handler {
	routes := make([]http.Handler, 0, len(handlers))
	for _, handler := range handlers {
		if handler != nil {
			routes = append(routes, handler)
		}
	}

	var next atomic.Uint64
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if len(routes) == 0 {
			respond(w, http.StatusServiceUnavailable)
			return
		}
		index := (next.Add(1) - 1) % uint64(len(routes))
		routes[index].ServeHTTP(w, r)
	})
}
