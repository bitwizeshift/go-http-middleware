// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package fingerprint

import (
	"crypto/tls"
	"net/http"
	"strings"

	"github.com/bitwizeshift/go-http-middleware/httpserver/auth"
	"github.com/bitwizeshift/go-http-middleware/httpserver/subnet"
)

// separator divides the values that one fingerprint is built from. It is a
// byte that does not occur in a header value, a cookie value, or an address.
const separator = "\x00"

// Source reads one attribute of a request that contributes to a fingerprint.
type Source interface {
	// Read returns the attribute of r as text, or an error if the attribute
	// cannot be read. A request that lacks the attribute yields an empty string
	// with no error.
	Read(r *http.Request) (string, error)
}

// SourceFunc is a function type that implements [Source].
type SourceFunc func(r *http.Request) (string, error)

// Read calls f.
func (f SourceFunc) Read(r *http.Request) (string, error) {
	return f(r)
}

var _ Source = (*SourceFunc)(nil)

// ClientAddrSource returns a [Source] that reads the client address located by
// resolver.
//
// It returns the error of resolver if resolver cannot locate an address.
func ClientAddrSource(resolver subnet.Resolver) Source {
	return &clientAddrSource{resolver: resolver}
}

type clientAddrSource struct {
	resolver subnet.Resolver
}

func (cas *clientAddrSource) Read(r *http.Request) (string, error) {
	addr, err := cas.resolver.ResolveAddr(r)
	if err != nil {
		return "", err
	}
	return addr.String(), nil
}

var _ Source = (*clientAddrSource)(nil)

// HeaderSource returns a [Source] that reads the value of each of names, in order.
// A header that is absent contributes an empty value. A header with several
// values contributes them joined by ",", so that a header sent once with a
// comma-separated value reads the same as one sent several times.
func HeaderSource(names ...string) Source {
	return headerSource(names)
}

type headerSource []string

func (hs headerSource) Read(r *http.Request) (string, error) {
	values := make([]string, 0, len(hs))
	for _, name := range hs {
		values = append(values, strings.Join(r.Header.Values(name), ","))
	}
	return strings.Join(values, separator), nil
}

var _ Source = (*headerSource)(nil)

// UserAgentSource returns a [Source] that reads the User-Agent header.
func UserAgentSource() Source {
	return HeaderSource("User-Agent")
}

// AcceptHeaderSource returns a [Source] that reads the AcceptHeaderSource,
// AcceptHeaderSource-Language, and AcceptHeaderSource-Encoding headers.
func AcceptHeaderSource() Source {
	return HeaderSource("Accept", "Accept-Language", "Accept-Encoding")
}

// CookieSource returns a [Source] that reads the value of the named cookie. A
// request without the cookie contributes an empty value.
func CookieSource(name string) Source {
	return &cookieSource{name: name}
}

type cookieSource struct {
	name string
}

func (cs *cookieSource) Read(r *http.Request) (string, error) {
	cookie, err := r.Cookie(cs.name)
	if err != nil {
		return "", nil
	}
	return cookie.Value, nil
}

var _ Source = (*cookieSource)(nil)

// TLSSource returns a [Source] that reads the TLSSource version, the cipher
// suite, and the negotiated protocol of the connection. A request that did not
// arrive over TLS contributes an empty value.
func TLSSource() Source {
	return tlsSource{}
}

type tlsSource struct{}

func (ts tlsSource) Read(r *http.Request) (string, error) {
	if r.TLS == nil {
		return "", nil
	}
	parts := []string{
		tls.VersionName(r.TLS.Version),
		tls.CipherSuiteName(r.TLS.CipherSuite),
		r.TLS.NegotiatedProtocol,
	}
	return strings.Join(parts, separator), nil
}

var _ Source = (*tlsSource)(nil)

// SubjectSource returns a [Source] that reads the ID of the [auth.SubjectSource]
// carried by the request context. A request without a SubjectSource contributes
// an empty value.
func SubjectSource() Source {
	return subjectSource{}
}

type subjectSource struct{}

func (ss subjectSource) Read(r *http.Request) (string, error) {
	subject, ok := auth.SubjectFrom(r.Context())
	if !ok {
		return "", nil
	}
	return subject.ID, nil
}

var _ Source = (*subjectSource)(nil)
