// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package cors

import (
	"slices"
	"time"
)

// OriginMatcher decides whether a policy admits an origin.
type OriginMatcher interface {
	// MatchOrigin reports whether origin is admitted. The origin is the value of
	// the Origin header, such as "https://example.com".
	MatchOrigin(origin string) bool
}

// OriginMatcherFunc is a function type that implements [OriginMatcher].
type OriginMatcherFunc func(origin string) bool

// MatchOrigin calls f.
func (f OriginMatcherFunc) MatchOrigin(origin string) bool {
	return f(origin)
}

var _ OriginMatcher = (*OriginMatcherFunc)(nil)

// Origins returns an [OriginMatcher] that admits an origin equal to one of
// origins. It admits no origin if origins is empty. The comparison is exact,
// which is how a browser compares an origin.
func Origins(origins ...string) OriginMatcher {
	return originList(slices.Clone(origins))
}

type originList []string

func (ol originList) MatchOrigin(origin string) bool {
	return slices.Contains(ol, origin)
}

var _ OriginMatcher = (*originList)(nil)

// AnyOrigin returns an [OriginMatcher] that admits each origin.
func AnyOrigin() OriginMatcher {
	return anyOrigin{}
}

type anyOrigin struct{}

func (ao anyOrigin) MatchOrigin(string) bool {
	return true
}

var _ OriginMatcher = (*anyOrigin)(nil)

// Policy states which cross-origin requests a server admits.
type Policy struct {
	// Origins decides which origins are admitted. A nil Origins admits none.
	Origins OriginMatcher

	// Methods are the methods a preflight request can ask for.
	Methods []string

	// Headers are the request headers a preflight request can ask for.
	Headers []string

	// Expose are the response headers the browser reveals to the script.
	Expose []string

	// Credentials permits the browser to send cookies and authorization.
	Credentials bool

	// MaxAge is how long the browser can hold a preflight result. A MaxAge
	// below one second is withheld, and the browser then uses its own default.
	MaxAge time.Duration
}

// admits reports whether p admits origin. It admits no empty origin, because a
// request without an Origin header is not a cross-origin request.
func (p Policy) admits(origin string) bool {
	if origin == "" || p.Origins == nil {
		return false
	}
	return p.Origins.MatchOrigin(origin)
}

// allowOrigin returns the Access-Control-Allow-Origin value for origin. It
// returns "*" only when p admits each origin and withholds credentials. A
// browser refuses "*" on a request that carries credentials.
func (p Policy) allowOrigin(origin string) string {
	if _, ok := p.Origins.(anyOrigin); ok && !p.Credentials {
		return "*"
	}
	return origin
}
