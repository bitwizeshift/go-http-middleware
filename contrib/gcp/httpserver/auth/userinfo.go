// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package auth

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/bitwizeshift/go-http-middleware/httpserver/auth"
	"github.com/bitwizeshift/go-http-middleware/httpserver/auth/cred"
)

// ErrMalformedUserInfo indicates that the user-info claims do not decode.
var ErrMalformedUserInfo = errors.New("malformed user info")

// UserInfoClaims holds the end-user claims forwarded by a trusted proxy.
type UserInfoClaims map[string]any

// UserInfoClaimsFrom returns the user info claims carried by subject and
// reports whether they are present.
func UserInfoClaimsFrom(subject auth.Subject) (UserInfoClaims, bool) {
	claims, ok := subject.Details.(UserInfoClaims)
	return claims, ok
}

// UserInfoVerifier decodes the unsigned end-user claims forwarded by API
// Gateway or Cloud Endpoints ESPv2. Authenticate the proxy before using it.
// The zero value is ready to use.
type UserInfoVerifier struct{}

// Verify returns the [auth.Subject] that credential describes, or an error
// wrapping [ErrMalformedUserInfo] if credential does not decode. The sub claim
// becomes the ID. The scope claim, or the scp claim, becomes the scopes.
func (v *UserInfoVerifier) Verify(_ context.Context, credential cred.Credential) (auth.Subject, error) {
	claims, err := v.decode(credential)
	if err != nil {
		return auth.Subject{}, &auth.AuthenticationError{Err: err}
	}
	return auth.Subject{
		ID:      v.id(claims),
		Scopes:  v.scopes(claims),
		Details: claims,
	}, nil
}

var _ auth.Verifier = (*UserInfoVerifier)(nil)

// decode reads credential as base64url JSON, with or without padding.
func (v *UserInfoVerifier) decode(credential cred.Credential) (UserInfoClaims, error) {
	encoded := strings.TrimRight(string(credential), "=")
	raw, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrMalformedUserInfo, err)
	}
	var claims map[string]any
	if err := json.Unmarshal(raw, &claims); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrMalformedUserInfo, err)
	}
	return UserInfoClaims(claims), nil
}

func (v *UserInfoVerifier) id(claims map[string]any) string {
	subject, _ := claims["sub"].(string)
	return subject
}

// scopes reads the "scope" claim as the space-delimited list defined by RFC
// 8693, falling back to the "scp" claim as a list of strings.
func (v *UserInfoVerifier) scopes(claims map[string]any) []string {
	if scope, ok := claims["scope"].(string); ok {
		return strings.Fields(scope)
	}
	values, ok := claims["scp"].([]any)
	if !ok {
		return nil
	}
	scopes := make([]string, 0, len(values))
	for _, value := range values {
		if scope, ok := value.(string); ok {
			scopes = append(scopes, scope)
		}
	}
	return scopes
}
