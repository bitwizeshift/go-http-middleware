// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package auth

import (
	"context"

	"google.golang.org/api/idtoken"
)

// Validator validates a Google-signed ID token.
type Validator interface {
	// Validate returns the payload of idToken, or an error if idToken is not a
	// valid token for audience.
	Validate(ctx context.Context, idToken, audience string) (*idtoken.Payload, error)
}

// ValidatorFunc is a function type that implements [Validator].
type ValidatorFunc func(ctx context.Context, idToken, audience string) (*idtoken.Payload, error)

// Validate calls f.
func (f ValidatorFunc) Validate(ctx context.Context, idToken, audience string) (*idtoken.Payload, error) {
	return f(ctx, idToken, audience)
}

var _ Validator = (*ValidatorFunc)(nil)

var _ Validator = (*idtoken.Validator)(nil)

// defaultValidator validates tokens with the Google certificate endpoints.
var defaultValidator Validator = ValidatorFunc(idtoken.Validate)
