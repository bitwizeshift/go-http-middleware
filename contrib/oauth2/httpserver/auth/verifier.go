// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package auth

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/bitwizeshift/go-http-middleware/httpserver/auth"
	"github.com/bitwizeshift/go-http-middleware/httpserver/auth/cred"
)

var (
	// ErrInactive indicates that the authorization server reports a token as not
	// active.
	ErrInactive = errors.New("token not active")

	// ErrIssuer indicates that a token names an issuer that is not accepted.
	ErrIssuer = errors.New("issuer not accepted")

	// ErrAudience indicates that a token does not name the accepted audience.
	ErrAudience = errors.New("audience not accepted")

	// ErrExpired indicates that a token reached its expiration time.
	ErrExpired = errors.New("token expired")
)

// IntrospectionVerifier verifies OAuth access tokens with an [Introspector].
type IntrospectionVerifier struct {
	// Introspector retrieves the information of each token. It is required.
	Introspector Introspector

	// Audience is the audience a token must name. An empty Audience accepts
	// every audience.
	Audience string

	// Issuer is the issuer a token must name. An empty Issuer accepts every
	// issuer.
	Issuer string
}

// Verify returns the [auth.Subject] that credential attests. The "sub" member of
// the introspection response becomes the subject ID, and the "scope" member
// becomes the subject scopes. [TokenInfoFrom] retrieves the full response from
// the subject.
//
// It returns an [auth.AuthenticationError] if the token is not accepted. The
// error wraps [ErrInactive], [ErrIssuer], [ErrAudience], or [ErrExpired]. If the
// introspection does not complete, Verify returns an error wrapping the error of
// the [Introspector].
func (v *IntrospectionVerifier) Verify(ctx context.Context, credential cred.Credential) (auth.Subject, error) {
	info, err := v.Introspector.Introspect(ctx, string(credential))
	if err != nil {
		return auth.Subject{}, fmt.Errorf("introspect token: %w", err)
	}

	if err := v.check(info); err != nil {
		return auth.Subject{}, &auth.AuthenticationError{Err: err}
	}

	return auth.Subject{
		ID:      info.Subject,
		Scopes:  strings.Fields(info.Scope),
		Details: info,
	}, nil
}

var _ auth.Verifier = (*IntrospectionVerifier)(nil)

// check returns the reason that info is not acceptable, or nil if it is.
func (v *IntrospectionVerifier) check(info TokenInfo) error {
	if !info.Active {
		return ErrInactive
	}
	if v.Issuer != "" && info.Issuer != v.Issuer {
		return fmt.Errorf("%w: got %q, want %q", ErrIssuer, info.Issuer, v.Issuer)
	}
	if v.Audience != "" && !slices.Contains(info.Audience, v.Audience) {
		return fmt.Errorf("%w: got %q, want %q", ErrAudience, info.Audience, v.Audience)
	}
	if info.Expires != 0 && time.Now().Unix() >= info.Expires {
		return ErrExpired
	}
	return nil
}
