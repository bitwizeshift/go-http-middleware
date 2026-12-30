// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package auth

import (
	"context"
	"fmt"
	"net/http"

	"github.com/bitwizeshift/go-http-middleware/httpserver/auth/cred"
)

// Authenticator establishes the [Subject] of an inbound request.
type Authenticator interface {
	// Authenticate returns the [Subject] of r, or an error if the request
	// could not be authenticated.
	Authenticate(r *http.Request) (Subject, error)
}

// AuthenticatorFunc is a function type that implements [Authenticator].
type AuthenticatorFunc func(r *http.Request) (Subject, error)

// Authenticate calls f.
func (f AuthenticatorFunc) Authenticate(r *http.Request) (Subject, error) {
	return f(r)
}

var _ Authenticator = (*AuthenticatorFunc)(nil)

// Verifier verifies a [Credential].
type Verifier interface {
	// Verify returns the [Subject] that credential attests, or an error
	// if the credential is not valid.
	Verify(ctx context.Context, credential cred.Credential) (Subject, error)
}

// VerifierFunc is a function type that implements [Verifier].
type VerifierFunc func(ctx context.Context, credential cred.Credential) (Subject, error)

// Verify calls f.
func (f VerifierFunc) Verify(ctx context.Context, credential cred.Credential) (Subject, error) {
	return f(ctx, credential)
}

var _ Verifier = (*VerifierFunc)(nil)

// TokenAuthenticator returns an [Authenticator] that reads a [Credential] with reader and
// validates it with verifier.
func TokenAuthenticator(reader cred.CredentialReader, verifier Verifier) Authenticator {
	return &tokenAuthenticator{
		reader:   reader,
		verifier: verifier,
	}
}

type tokenAuthenticator struct {
	reader   cred.CredentialReader
	verifier Verifier
}

func (ta *tokenAuthenticator) Authenticate(r *http.Request) (Subject, error) {
	credential, err := ta.reader.ReadCredential(r)
	if err != nil {
		return Subject{}, fmt.Errorf("%w: %w", ErrUnauthenticated, err)
	}
	ctx := r.Context()
	return ta.verifier.Verify(ctx, credential)
}

var _ Authenticator = (*tokenAuthenticator)(nil)
