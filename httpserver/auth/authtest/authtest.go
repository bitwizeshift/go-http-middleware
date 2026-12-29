/*
Package authtest provides test-doubles and helpers for the [auth] package. This
provides doubles for controlling [CredentialReader]s, [Authenticator]s,
[Verifier]s, and [Authorizer]s.
*/
package authtest

import (
	"context"
	"fmt"
	"net/http"

	"github.com/bitwizeshift/go-http-middleware/httpserver/auth"
	"github.com/bitwizeshift/go-http-middleware/httpserver/auth/cred"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

func RejectAuthentication() auth.Authenticator {
	return &stubAuthenticator{
		err: fmt.Errorf("authentication rejected"),
	}
}

func RejectAuthenticationWith(err error) auth.Authenticator {
	return auth.AuthenticatorFunc(func(*http.Request) (auth.Subject, error) {
		return auth.Subject{}, err
	})
}

func AuthenticateAs(subject auth.Subject) auth.Authenticator {
	return &stubAuthenticator{
		subject: subject,
	}
}

type stubAuthenticator struct {
	subject auth.Subject
	err     error
}

func (sa *stubAuthenticator) Authenticate(*http.Request) (auth.Subject, error) {
	return sa.subject, sa.err
}

var _ auth.Authenticator = (*stubAuthenticator)(nil)

// StaticVerifier returns an [auth.Verifier] that always returns the specified
// subject.
func StaticVerifier(subject auth.Subject) auth.Verifier {
	return auth.VerifierFunc(func(context.Context, cred.Credential) (auth.Subject, error) {
		return subject, nil
	})
}

// ErrVerifier returns an [auth.Verifier] that always returns the specified
// error.
func ErrVerifier(err error) auth.Verifier {
	return auth.VerifierFunc(func(context.Context, cred.Credential) (auth.Subject, error) {
		return auth.Subject{}, err
	})
}

func CompareAuthenticationErrors() cmp.Option {
	return cmp.Comparer(func(lhs, rhs *auth.AuthenticationError) bool {
		if lhs == nil || rhs == nil {
			return lhs == rhs
		}

		return cmp.Equal(lhs.Scheme, rhs.Scheme) &&
			cmp.Equal(lhs.Err, rhs.Err, cmpopts.EquateErrors())
	})
}

func CompareAuthorizationErrors() cmp.Option {
	return cmp.Comparer(func(lhs, rhs *auth.AuthorizationError) bool {
		if lhs == nil || rhs == nil {
			return lhs == rhs
		}

		return cmp.Equal(lhs.Requirement, rhs.Requirement) &&
			cmp.Equal(lhs.Required, rhs.Required) &&
			cmp.Equal(lhs.Actual, rhs.Actual)
	})
}
