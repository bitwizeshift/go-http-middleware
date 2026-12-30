// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package auth

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"

	"google.golang.org/api/idtoken"

	"github.com/bitwizeshift/go-http-middleware/httpserver/auth"
	"github.com/bitwizeshift/go-http-middleware/httpserver/auth/cred"
)

// ErrIssuer indicates that a token names an issuer that is not accepted.
var ErrIssuer = errors.New("issuer not accepted")

// IAPIssuer is the issuer of the JWTs that IAP attaches to a request.
const IAPIssuer = "https://cloud.google.com/iap"

// googleIssuers are the issuers of ID tokens minted for Google accounts and
// service accounts.
var googleIssuers = []string{
	"https://accounts.google.com",
	"accounts.google.com",
}

// IDTokenVerifier verifies Google-signed ID tokens.
type IDTokenVerifier struct {
	// Audience is the audience a token must name. An empty Audience accepts
	// every audience.
	Audience string

	// Issuers are the issuers a token may name. It is the Google account
	// issuers if empty.
	Issuers []string

	// Validator validates the token. It is [idtoken.Validate] if nil.
	Validator Validator
}

// Verify returns an [auth.Subject] whose ID is the sub claim of credential, or
// an error wrapping [auth.ErrUnauthenticated] if credential is not a valid
// token. The subject holds no scopes.
func (v *IDTokenVerifier) Verify(ctx context.Context, credential cred.Credential) (auth.Subject, error) {
	payload, err := v.VerifyPayload(ctx, credential)
	if err != nil {
		return auth.Subject{}, err
	}
	return auth.Subject{ID: payload.Subject}, nil
}

var _ auth.Verifier = (*IDTokenVerifier)(nil)

// VerifyPayload returns the claims of credential, or an error wrapping
// [auth.ErrUnauthenticated] if credential is not a valid token.
func (v *IDTokenVerifier) VerifyPayload(ctx context.Context, credential cred.Credential) (*idtoken.Payload, error) {
	validator := cmp.Or(v.Validator, defaultValidator)

	payload, err := validator.Validate(ctx, string(credential), v.Audience)
	if err != nil {
		return nil, &auth.AuthenticationError{Err: err}
	}
	if err := v.checkIssuer(payload.Issuer); err != nil {
		return nil, &auth.AuthenticationError{Err: err}
	}
	return payload, nil
}

func (v *IDTokenVerifier) checkIssuer(issuer string) error {
	issuers := v.Issuers
	if len(issuers) == 0 {
		issuers = googleIssuers
	}
	if !slices.Contains(issuers, issuer) {
		return fmt.Errorf("%w: %q", ErrIssuer, issuer)
	}
	return nil
}
