// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package subnet

import (
	"errors"
	"fmt"
	"strings"
)

var (
	// ErrUnresolved indicates that the client address of a request could not be
	// determined. Every [ResolveError] matches it.
	ErrUnresolved = errors.New("client address unresolved")

	// ErrBadPrefix indicates that a string does not denote a prefix.
	ErrBadPrefix = errors.New("not a prefix")
)

// ResolveError describes why a [Resolver] could not determine the client
// address of a request.
type ResolveError struct {
	// Source is the name of the location that holds the address, such as
	// "remote addr" or the name of a header. It is empty if the error names no
	// location.
	Source string

	// Value is the text from Source. It is empty if Source holds no text.
	Value string

	// Err is the underlying cause, or nil if none was recorded.
	Err error
}

// Error returns the message describing e.
func (e *ResolveError) Error() string {
	parts := make([]string, 0, 3)
	if source := e.source(); source != "" {
		parts = append(parts, source)
	}
	parts = append(parts, ErrUnresolved.Error())
	if e.Err != nil {
		parts = append(parts, e.Err.Error())
	}
	return strings.Join(parts, ": ")
}

func (e *ResolveError) source() string {
	switch {
	case e.Source != "" && e.Value != "":
		return fmt.Sprintf("%s %q", e.Source, e.Value)
	case e.Value != "":
		return fmt.Sprintf("%q", e.Value)
	}
	return e.Source
}

// Unwrap returns [ErrUnresolved], along with the underlying cause of e if one
// was recorded.
func (e *ResolveError) Unwrap() []error {
	if e.Err == nil {
		return []error{ErrUnresolved}
	}
	return []error{ErrUnresolved, e.Err}
}

var _ error = (*ResolveError)(nil)
