// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package auth

import (
	"errors"
	"fmt"
	"strings"
)

var (
	// ErrUnauthenticated indicates that a request carries no valid credential.
	// Every [AuthenticationError] matches it.
	ErrUnauthenticated = errors.New("unauthenticated")

	// ErrUnauthorized indicates that an authenticated [Subject] lacks
	// permission to perform a request. Every [AuthorizationError] matches it.
	ErrUnauthorized = errors.New("unauthorized")
)

// AuthenticationError describes why a request could not be authenticated.
type AuthenticationError struct {
	// Scheme is the authentication scheme the request was expected to use, or
	// is empty if the failure names no scheme.
	Scheme string

	// Err is the underlying cause, or nil if none was recorded.
	Err error
}

// Error returns the message describing e.
func (e *AuthenticationError) Error() string {
	parts := make([]string, 0, 3)
	if e.Scheme != "" {
		parts = append(parts, strings.ToLower(e.Scheme))
	}
	parts = append(parts, ErrUnauthenticated.Error())
	if e.Err != nil {
		parts = append(parts, e.Err.Error())
	}
	return strings.Join(parts, ": ")
}

// Unwrap returns [ErrUnauthenticated], along with the underlying cause of e if
// one was recorded.
func (e *AuthenticationError) Unwrap() []error {
	if e.Err == nil {
		return []error{ErrUnauthenticated}
	}
	return []error{ErrUnauthenticated, e.Err}
}

var _ error = (*AuthenticationError)(nil)

// AuthorizationError describes why an authenticated [Subject] was refused.
type AuthorizationError struct {
	// Requirement names the check that refused the request, such as "scope".
	Requirement string

	// Required are the values the request needed to satisfy Requirement.
	Required []string

	// Actual are the values the [Subject] held, and is empty if it held none.
	Actual []string
}

// Error returns the message describing e.
func (e *AuthorizationError) Error() string {
	return fmt.Sprintf("%s %q: %s", e.Requirement, e.Required, ErrUnauthorized)
}

// Unwrap returns [ErrUnauthorized].
func (e *AuthorizationError) Unwrap() error {
	return ErrUnauthorized
}

var _ error = (*AuthorizationError)(nil)
