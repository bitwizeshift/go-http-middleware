// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package requestkey

import (
	"net/http"
	"strings"

	"github.com/bitwizeshift/go-http-middleware/httpserver/subnet"
)

// Keyer objects are used to identify stable elements of an [http.Request]
// for the purposes of referencing and detection. Unlike fingerprinting, which
// is used for user _identity_, keying is used to determine elements of a
// request that are consistent, potentially across different identities.
//
// Some basic use-cases for request keying are:
//
//   - Caching endpoints based on the key, which may include canonicalized URL
//     paths / identifying parameters
//   - Rate-limiting requests for a given service across all parameters
//   - etc.
type Keyer interface {
	// Key returns the key of r, or an error if r cannot identify an entity.
	Key(r *http.Request) (string, error)
}

// Func is a function type that implements [Keyer].
type Func func(r *http.Request) (string, error)

// Key calls f.
func (f Func) Key(r *http.Request) (string, error) {
	return f(r)
}

var _ Keyer = (*Func)(nil)

// Source returns a [Keyer] that names the client address located by
// resolver. Each key has the form "addr:" followed by the address.
//
// It returns the error of resolver if resolver cannot locate an address.
func Source(resolver subnet.Resolver) Keyer {
	return &sourceKeyer{resolver: resolver}
}

type sourceKeyer struct {
	resolver subnet.Resolver
}

func (sk *sourceKeyer) Key(r *http.Request) (string, error) {
	addr, err := sk.resolver.ResolveAddr(r)
	if err != nil {
		return "", err
	}
	return "addr:" + addr.String(), nil
}

var _ Keyer = (*sourceKeyer)(nil)

// URL returns a [Keyer] that names a page by the request method and the
// request URI. Each key has the form "GET /path?query".
func URL() Keyer {
	return urlKeyer{}
}

type urlKeyer struct{}

func (uk urlKeyer) Key(r *http.Request) (string, error) {
	return r.Method + " " + r.URL.RequestURI(), nil
}

var _ Keyer = (*urlKeyer)(nil)

// Prefixer returns a [Keyer] that prepends prefix and ":" to each key from
// keyer. It keeps two middleware that share one store apart.
//
// It returns the error of keyer if keyer fails.
func Prefixer(prefix string, keyer Keyer) Keyer {
	return &prefixKeyer{
		prefix: prefix,
		keyer:  keyer,
	}
}

type prefixKeyer struct {
	prefix string
	keyer  Keyer
}

func (pk *prefixKeyer) Key(r *http.Request) (string, error) {
	key, err := pk.keyer.Key(r)
	if err != nil {
		return "", err
	}
	return pk.prefix + ":" + key, nil
}

var _ Keyer = (*prefixKeyer)(nil)

// Concat returns a [Keyer] that concatenates the results of each keyer into a
// single, larger key. This enables more complex form of key creation using
// multiple signals.
func Concat(keyers ...Keyer) Keyer {
	return concatenateKeyer(keyers)
}

type concatenateKeyer []Keyer

func (c concatenateKeyer) Key(r *http.Request) (string, error) {
	var result strings.Builder
	for i, keyer := range c {
		key, err := keyer.Key(r)
		if err != nil {
			return "", err
		}
		if i > 0 {
			result.WriteByte('|')
		}
		result.WriteString(key)
	}
	return result.String(), nil
}
