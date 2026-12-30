// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package subnet

import (
	"net/http"
	"net/netip"
	"slices"
	"strings"
)

// Resolver locates the client address of an inbound request.
type Resolver interface {
	// ResolveAddr returns the address of the client that issued r, or an error
	// wrapping [ErrUnresolved] if no address can be determined.
	ResolveAddr(r *http.Request) (netip.Addr, error)
}

// ResolverFunc is a function type that implements [Resolver].
type ResolverFunc func(r *http.Request) (netip.Addr, error)

// ResolveAddr calls f.
func (f ResolverFunc) ResolveAddr(r *http.Request) (netip.Addr, error) {
	return f(r)
}

var _ Resolver = (*ResolverFunc)(nil)

// RemoteAddr returns a [Resolver] that reads the address from the connection
// the request arrived on. If a proxy is between the client and the server, this
// is the address of the proxy.
//
// It returns an error wrapping [ErrUnresolved] if the connection does not name
// an address.
func RemoteAddr() Resolver {
	return remoteAddrResolver{}
}

type remoteAddrResolver struct{}

func (rar remoteAddrResolver) ResolveAddr(r *http.Request) (netip.Addr, error) {
	addr, err := rar.parse(r.RemoteAddr)
	if err != nil {
		return netip.Addr{}, &ResolveError{
			Source: "remote addr",
			Value:  r.RemoteAddr,
			Err:    err,
		}
	}
	return addr, nil
}

// parse reads s as an address with a port, or as an address without one.
func (rar remoteAddrResolver) parse(s string) (netip.Addr, error) {
	if addrPort, err := netip.ParseAddrPort(s); err == nil {
		return normalize(addrPort.Addr()), nil
	}
	addr, err := netip.ParseAddr(s)
	if err != nil {
		return netip.Addr{}, err
	}
	return normalize(addr), nil
}

var _ Resolver = (*remoteAddrResolver)(nil)

// Forwarded returns a [Resolver] that reads the address from the named header,
// which holds a comma-separated list of addresses, such as X-Forwarded-For.
//
// It searches the list from the end and returns the first address that is not
// within trusted. If trusted is empty, it returns the last address.
//
// It returns an error wrapping [ErrUnresolved] if the header is absent, if an
// entry does not name an address, or if every address is within trusted.
func Forwarded(header string, trusted ...netip.Prefix) Resolver {
	return &forwardedResolver{
		header:  header,
		trusted: trusted,
	}
}

type forwardedResolver struct {
	header  string
	trusted []netip.Prefix
}

func (fr *forwardedResolver) ResolveAddr(r *http.Request) (netip.Addr, error) {
	value := r.Header.Get(fr.header)
	if strings.TrimSpace(value) == "" {
		return netip.Addr{}, fr.err(value, nil)
	}

	for _, entry := range slices.Backward(strings.Split(value, ",")) {
		addr, err := netip.ParseAddr(strings.TrimSpace(entry))
		if err != nil {
			return netip.Addr{}, fr.err(value, err)
		}
		if addr = normalize(addr); !contains(fr.trusted, addr) {
			return addr, nil
		}
	}
	return netip.Addr{}, fr.err(value, nil)
}

func (fr *forwardedResolver) err(value string, err error) error {
	return &ResolveError{
		Source: fr.header,
		Value:  value,
		Err:    err,
	}
}

var _ Resolver = (*forwardedResolver)(nil)

// FirstAddr returns a [Resolver] that yields the address produced by the first
// of resolvers to succeed. It fails with the error of the last resolver to be
// tried, and with [ErrUnresolved] when resolvers is empty.
func FirstAddr(resolvers ...Resolver) Resolver {
	return firstResolver(resolvers)
}

type firstResolver []Resolver

func (fr firstResolver) ResolveAddr(r *http.Request) (netip.Addr, error) {
	var err error = &ResolveError{}
	for _, resolver := range fr {
		var addr netip.Addr
		if addr, err = resolver.ResolveAddr(r); err == nil {
			return addr, nil
		}
	}
	return netip.Addr{}, err
}

var _ Resolver = (*firstResolver)(nil)
