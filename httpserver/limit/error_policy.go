// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package limit

import "net/http"

// ErrorPolicy receives each error that [Requests] meets while it serves a
// request.
type ErrorPolicy interface {
	// OnKeyError receives the error of the Keyer. Requests refuses the request
	// after this error.
	OnKeyError(r *http.Request, err error)

	// OnLimitError receives the error of the Limiter. Requests forwards the
	// request after this error, so the request does not count against a limit.
	OnLimitError(r *http.Request, err error)
}

// noOpErrorPolicy is the [ErrorPolicy] that does nothing.
type noOpErrorPolicy struct{}

func (noOpErrorPolicy) OnKeyError(*http.Request, error) {}

func (noOpErrorPolicy) OnLimitError(*http.Request, error) {}

var _ ErrorPolicy = noOpErrorPolicy{}
