// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package authtest

import (
	"context"

	"github.com/bitwizeshift/go-http-middleware/contrib/oauth2/httpserver/auth"
)

// Introspector returns an [auth.Introspector] that returns info for every
// token.
func Introspector(info auth.TokenInfo) auth.Introspector {
	return fixedIntrospector{info: info}
}

type fixedIntrospector struct {
	info auth.TokenInfo
}

func (fi fixedIntrospector) Introspect(context.Context, string) (auth.TokenInfo, error) {
	return fi.info, nil
}

var _ auth.Introspector = (*fixedIntrospector)(nil)

// ErrIntrospector returns an [auth.Introspector] that returns err for every
// token.
func ErrIntrospector(err error) auth.Introspector {
	return errIntrospector{err: err}
}

type errIntrospector struct {
	err error
}

func (ei errIntrospector) Introspect(context.Context, string) (auth.TokenInfo, error) {
	return auth.TokenInfo{}, ei.err
}

var _ auth.Introspector = (*errIntrospector)(nil)
