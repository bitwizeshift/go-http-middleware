// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package auth

import (
	"context"
	"errors"

	"google.golang.org/api/idtoken"

	"github.com/bitwizeshift/go-http-middleware/httpserver/auth"
	"github.com/bitwizeshift/go-http-middleware/httpserver/auth/cred"
)

var (
	// ErrServiceAccount indicates that the ID token does not identify the expected account.
	ErrServiceAccount = errors.New("service account not accepted")

	// ErrMissingAudience indicates that the verifier requires a target audience.
	ErrMissingAudience = errors.New("missing audience")
)

// ServiceAccountVerifier verifies Google ID tokens for a specific service
// account and target. It works with authenticated Pub/Sub push subscriptions,
// Cloud Tasks, Cloud Scheduler and other callers that send OIDC ID tokens.
type ServiceAccountVerifier struct {
	// Audience is the required target audience, typically the endpoint URL.
	Audience string

	// ServiceAccount is the account's unique numeric ID or verified email
	// address. Prefer the ID when the token omits email or the account could
	// be deleted and recreated with the same name.
	ServiceAccount string

	// Validator validates the ID token. It is [idtoken.Validate] if nil.
	Validator Validator
}

// Verify returns a subject with the account's unique ID. It returns an
// [auth.AuthenticationError] if the token is invalid, the audience is empty,
// or the account does not match.
func (v *ServiceAccountVerifier) Verify(ctx context.Context, credential cred.Credential) (auth.Subject, error) {
	if v.Audience == "" {
		return auth.Subject{}, &auth.AuthenticationError{Err: ErrMissingAudience}
	}
	verifier := IDTokenVerifier{Audience: v.Audience, Validator: v.Validator}
	payload, err := verifier.VerifyPayload(ctx, credential)
	if err != nil {
		return auth.Subject{}, err
	}
	if !v.matches(payload) {
		return auth.Subject{}, &auth.AuthenticationError{Err: ErrServiceAccount}
	}
	return auth.Subject{ID: payload.Subject}, nil
}

var _ auth.Verifier = (*ServiceAccountVerifier)(nil)

func (v *ServiceAccountVerifier) matches(payload *idtoken.Payload) bool {
	if v.ServiceAccount == "" || payload.Subject == "" {
		return false
	}
	if payload.Subject == v.ServiceAccount {
		return true
	}
	return payload.Claims["email_verified"] == true && payload.Claims["email"] == v.ServiceAccount
}
