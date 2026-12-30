// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package cache

import "net/http"

// ErrorPolicy receives each error that [Page] meets while it serves a
// request. Page forwards the request after each error.
type ErrorPolicy interface {
	// OnKeyError receives the error of the Keyer.
	OnKeyError(r *http.Request, err error)

	// OnGetError receives the error of Cache.Get, or the error of a stored
	// page that cannot be decoded.
	OnGetError(r *http.Request, err error)

	// OnSetError receives the error of Cache.Set.
	OnSetError(r *http.Request, err error)
}

// noOpErrorPolicy is the [ErrorPolicy] that does nothing.
type noOpErrorPolicy struct{}

func (noOpErrorPolicy) OnKeyError(*http.Request, error) {}

func (noOpErrorPolicy) OnGetError(*http.Request, error) {}

func (noOpErrorPolicy) OnSetError(*http.Request, error) {}

var _ ErrorPolicy = noOpErrorPolicy{}
