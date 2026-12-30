// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package cred provides a number of [CredentialReader] mechanisms that are common
// for standard HTTP authentication. This list is deliberately not exhaustive, but
// makes it easy to compose simple or common mechanisms in an abstract/easy to use
// way.
//
// This package is extensible, with the explicit expectation that callers can
// extend and provide custom [CredentialReader]s to handle their custom needs if
// the default set provided here is not sufficient.
//
// The minimal set provided by this package are:
//
//   - Header-based credentials
//   - With explicit support for the Authorization-header that may use different
//     authorization schemes
//   - Cookie-based credentials
//
// # Handling Custom Credentials
//
// If the provided default set is not sufficient, which may be the case for more
// complicated or custom APIs, this package is deliberately designed to be
// extensible. You simply need to define a custom [CredentialReader] and any
// auth middleware using this will work as expected.
//
// Although it is not required, it is *strongly advised* for custom readers to
// return [CredentialError] error objects on absent credentials. Surfacing this with
// appropriate kind/field value information allows auth-middleware to introspect
// the error and respond appropriately. For example Authorization Scheme-based
// failures change the response-header. This also, in general, makes it much
// easier for developers to introspect into this as well.
package cred

import (
	"cmp"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// Kind is the underlying kind of credential that may be read from a
// [CredentialReader]. This is not a closed set; it may be extended by callers
// for custom credential mechanisms; though a default list of named value is
// already supplied for common http mechanisms.
type Kind string

const (
	// KindCookie names a credential that may be stored in a browser cookie.
	KindCookie Kind = "cookie"

	// KindScheme names a credential that may be stored in a authorization scheme.
	KindScheme Kind = "scheme"

	// KindHeader names a credential that may be stored in a generic request
	// header.
	KindHeader Kind = "header"
)

// CredentialError is an error that may be surfaced from
// [CredentialReader]s. This error acts as a signal to [auth.Authenticator]s so
// that fields like the Schema can be forwarded along in the response to auth
// middleware.
//
// Implementations of custom [CredentialReader]s should prefer returning an object
// of this type to make the returned error easier to introspect and analyze
// programmatically -- though this is not a strict/hard requirement for
// implementors.
//
// All fields are required.
type CredentialError struct {
	// Kind is the authentication scheme the request was expected to use.
	Kind Kind

	// Field is the value associated to the credential kind that was either absent
	// or empty.
	Field string

	// Reason is an underlying reason error for the failure.
	Reason error
}

// Error returns the message describing e.
func (e *CredentialError) Error() string {
	return fmt.Sprintf("credential %s field %q: %v", e.Kind, e.Field, e.Reason)
}

// Unwrap returns the underlying error reason.
func (e *CredentialError) Unwrap() error {
	return e.Reason
}

var (
	// ErrMissingHeader is an error signaling that the expected request header was
	// either not provided in the request, or was assigned an empty field.
	ErrMissingHeader = errors.New("header not in request")

	// ErrMissingAuthCredential is an error signaling that an Authorization
	// header is explicitly empty and lacks a credential.
	ErrMissingAuthCredential = errors.New("authorization credential missing")

	// ErrNoCredential is an error signaling that no [CredentialReader] was
	// available to read a credential.
	ErrNoCredential = errors.New("no credential")
)

// Credential is a raw, unverified credential carried by a request.
type Credential string

// CredentialReader locates the [Credential] carried by a request.
//
// Implementors of this interface are *strongly encouraged* to return
// [CredentialError] objects on error to help better signal the underlying
// failure reason to the upstream caller. This is not a hard requirement on the
// contract.
type CredentialReader interface {
	// ReadCredential returns the [Credential] carried by r.
	ReadCredential(r *http.Request) (Credential, error)
}

// CredentialReaderFunc is a function type that implements [CredentialReader].
type CredentialReaderFunc func(r *http.Request) (Credential, error)

// ReadCredential calls f.
func (f CredentialReaderFunc) ReadCredential(r *http.Request) (Credential, error) {
	return f(r)
}

var _ CredentialReader = (*CredentialReaderFunc)(nil)

// Bearer returns a [CredentialReader] that reads the credential from the
// Authorization header using the "Bearer" [Scheme].
func Bearer() CredentialReader {
	return Scheme("Bearer")
}

// Scheme returns a [CredentialReader] that reads the credential from the
// Authorization header using the named authentication scheme. The scheme is
// matched without regard to case, and is reported in the [CredentialError]
// of a failed read.
func Scheme(scheme string) CredentialReader {
	return schemeReader(scheme)
}

type schemeReader string

func (sr schemeReader) ReadCredential(r *http.Request) (Credential, error) {
	header := r.Header.Get("Authorization")
	scheme, credential, ok := strings.Cut(header, " ")
	if !ok || !strings.EqualFold(scheme, string(sr)) {
		return "", sr.err(ErrMissingHeader)
	}
	credential = strings.TrimSpace(credential)
	if credential == "" {
		return "", sr.err(ErrMissingAuthCredential)
	}
	return Credential(credential), nil
}

func (sr schemeReader) err(reason error) error {
	return &CredentialError{
		Kind:   KindScheme,
		Field:  string(sr),
		Reason: reason,
	}
}

var _ CredentialReader = (*schemeReader)(nil)

// Header returns a [CredentialReader] that reads the credential from the named
// header.
func Header(name string) CredentialReader {
	return headerReader(name)
}

type headerReader string

func (hr headerReader) ReadCredential(r *http.Request) (Credential, error) {
	credential := strings.TrimSpace(r.Header.Get(string(hr)))
	if credential == "" {
		return "", &CredentialError{
			Kind:   KindHeader,
			Field:  string(hr),
			Reason: ErrMissingHeader,
		}
	}
	return Credential(credential), nil
}

var _ CredentialReader = (*headerReader)(nil)

// Cookie returns a [CredentialReader] that reads the credential from the named
// cookie.
func Cookie(name string) CredentialReader {
	return cookieReader(name)
}

type cookieReader string

func (cr cookieReader) ReadCredential(r *http.Request) (Credential, error) {
	cookie, err := r.Cookie(string(cr))
	if err != nil || cookie.Value == "" {
		return "", &CredentialError{
			Kind:   KindCookie,
			Field:  string(cr),
			Reason: cmp.Or(err, http.ErrNoCookie),
		}
	}
	return Credential(cookie.Value), nil
}

var _ CredentialReader = (*cookieReader)(nil)

// FirstCredential returns a [CredentialReader] that yields the credential
// produced by the first of readers to succeed. On failure, it returns a joined
// error containing all of the underlying failures. If readers is empty, it
// returns [ErrNoCredential].
func FirstCredential(readers ...CredentialReader) CredentialReader {
	return firstReader(readers)
}

type firstReader []CredentialReader

func (fr firstReader) ReadCredential(r *http.Request) (Credential, error) {
	if len(fr) == 0 {
		return "", ErrNoCredential
	}
	var errs []error
	for _, reader := range fr {
		credential, err := reader.ReadCredential(r)
		if err == nil {
			return credential, nil
		}
		errs = append(errs, err)
	}
	return "", errors.Join(errs...)
}

var _ CredentialReader = (*firstReader)(nil)
