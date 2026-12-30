// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package subnettest

import (
	"net/http"
	"net/netip"

	"github.com/bitwizeshift/go-http-middleware/httpserver/subnet"
)

// Resolver returns a [subnet.Resolver] that resolves every request to addr.
func Resolver(addr netip.Addr) subnet.Resolver {
	return addrResolver{addr: addr}
}

type addrResolver struct {
	addr netip.Addr
}

func (ar addrResolver) ResolveAddr(*http.Request) (netip.Addr, error) {
	return ar.addr, nil
}

var _ subnet.Resolver = (*addrResolver)(nil)

// ErrResolver returns a [subnet.Resolver] that resolves no request, and fails
// with a [subnet.ResolveError] wrapping err. The failure matches both err and
// [subnet.ErrUnresolved].
func ErrResolver(err error) subnet.Resolver {
	return errResolver{err: err}
}

type errResolver struct {
	err error
}

func (er errResolver) ResolveAddr(*http.Request) (netip.Addr, error) {
	return netip.Addr{}, &subnet.ResolveError{
		Source: "subnettest",
		Err:    er.err,
	}
}

var _ subnet.Resolver = (*errResolver)(nil)
