// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package auth

import (
	"net/http"
	"slices"
)

// Authorizer decides whether a [Subject] may perform a request.
type Authorizer interface {
	// Authorize returns nil if subject may perform r, otherwise an error
	// wrapping [ErrUnauthorized].
	Authorize(r *http.Request, subject Subject) error
}

// AuthorizerFunc is a function type that implements [Authorizer].
type AuthorizerFunc func(r *http.Request, subject Subject) error

// Authorize calls f.
func (f AuthorizerFunc) Authorize(r *http.Request, subject Subject) error {
	return f(r, subject)
}

var _ Authorizer = (*AuthorizerFunc)(nil)

// RequireScopes returns an [Authorizer] that admits a [Subject] holding every
// scope in scopes. A [Subject] holding no scopes is refused unless scopes is
// empty. Refusals carry an [AuthorizationError] with a Requirement of "scope".
func RequireScopes(scopes ...string) Authorizer {
	return scopeAuthorizer(scopes)
}

type scopeAuthorizer []string

func (sa scopeAuthorizer) Authorize(_ *http.Request, subject Subject) error {
	for _, scope := range sa {
		if !slices.Contains(subject.Scopes, scope) {
			return &AuthorizationError{
				Requirement: "scope",
				Required:    sa,
				Actual:      subject.Scopes,
			}
		}
	}
	return nil
}

var _ Authorizer = (*scopeAuthorizer)(nil)

// RequireSubjects returns an [Authorizer] that admits a [Subject] whose ID is
// one of ids. A [Subject] with an empty ID is refused. Refusals carry an
// [AuthorizationError] with a Requirement of "subject".
func RequireSubjects(ids ...string) Authorizer {
	return subjectAuthorizer(ids)
}

type subjectAuthorizer []string

func (sa subjectAuthorizer) Authorize(_ *http.Request, subject Subject) error {
	if subject.ID != "" && slices.Contains(sa, subject.ID) {
		return nil
	}
	return &AuthorizationError{
		Requirement: "subject",
		Required:    sa,
		Actual:      sa.granted(subject.ID),
	}
}

func (sa subjectAuthorizer) granted(id string) []string {
	if id == "" {
		return nil
	}
	return []string{id}
}

var _ Authorizer = (*subjectAuthorizer)(nil)

// RequireAll returns an [Authorizer] that admits a request accepted by every
// authorizer, and returns the first refusal otherwise. It admits every request
// when authorizers is empty.
func RequireAll(authorizers ...Authorizer) Authorizer {
	return allAuthorizer(authorizers)
}

type allAuthorizer []Authorizer

func (aa allAuthorizer) Authorize(r *http.Request, subject Subject) error {
	for _, authorizer := range aa {
		if err := authorizer.Authorize(r, subject); err != nil {
			return err
		}
	}
	return nil
}

var _ Authorizer = (*allAuthorizer)(nil)

// RequireAny returns an [Authorizer] that admits a request accepted by at least
// one authorizer, and returns the last refusal otherwise. It refuses every
// request when authorizers is empty.
func RequireAny(authorizers ...Authorizer) Authorizer {
	return anyAuthorizer(authorizers)
}

type anyAuthorizer []Authorizer

func (aa anyAuthorizer) Authorize(r *http.Request, subject Subject) error {
	var err error = &AuthorizationError{Requirement: "any"}
	for _, authorizer := range aa {
		if err = authorizer.Authorize(r, subject); err == nil {
			return nil
		}
	}
	return err
}

var _ Authorizer = (*anyAuthorizer)(nil)
