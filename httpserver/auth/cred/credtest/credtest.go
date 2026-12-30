// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package credtest

import (
	"net/http"

	"github.com/bitwizeshift/go-http-middleware/httpserver/auth/cred"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

// CompareCredentialErrors returns a [cmp.Option] that compares
// [cred.CredentialError] objects.
func CompareCredentialErrors() cmp.Option {
	return cmp.Comparer(func(lhs, rhs *cred.CredentialError) bool {
		if lhs == nil || rhs == nil {
			return lhs == rhs
		}
		return cmp.Equal(lhs.Kind, rhs.Kind) &&
			cmp.Equal(lhs.Field, rhs.Field) &&
			cmp.Equal(lhs.Reason, rhs.Reason, cmpopts.EquateErrors())
	})
}

// StaticReader returns a [cred.CredentialReader] that always returns the exact same
// credential, which makes it easier to pin behaviors in tests.
func StaticReader(c cred.Credential) cred.CredentialReader {
	return cred.CredentialReaderFunc(func(*http.Request) (cred.Credential, error) {
		return c, nil
	})
}

// ErrReader returns a consistent
func ErrReader(kind cred.Kind, field string, reason error) cred.CredentialReader {
	return cred.CredentialReaderFunc(func(*http.Request) (cred.Credential, error) {
		return "", &cred.CredentialError{
			Kind:   kind,
			Field:  field,
			Reason: reason,
		}
	})
}
