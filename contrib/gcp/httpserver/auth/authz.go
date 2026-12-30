// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package auth

import (
	"net/http"
	"slices"

	"github.com/bitwizeshift/go-http-middleware/httpserver/auth"
)

// RequireHostedDomain returns an [auth.Authorizer] that admits
// IAP identities belonging to one of domains.
func RequireHostedDomain(domains ...string) auth.Authorizer {
	return auth.AuthorizerFunc(func(_ *http.Request, subject auth.Subject) error {
		claims, ok := IAPClaimsFrom(subject)
		if ok && claims.HostedDomain != "" && slices.Contains(domains, claims.HostedDomain) {
			return nil
		}

		var actual []string
		if ok && claims.HostedDomain != "" {
			actual = append(actual, claims.HostedDomain)
		}

		return &auth.AuthorizationError{
			Requirement: "hosted-domain",
			Required:    domains,
			Actual:      actual,
		}
	})
}

// RequireAccessLevel returns an [auth.Authorizer] that admits
// requests satisfying the specified IAP access level.
func RequireAccessLevel(level string) auth.Authorizer {
	return auth.AuthorizerFunc(func(_ *http.Request, subject auth.Subject) error {
		claims, ok := IAPClaimsFrom(subject)
		if ok && level != "" && slices.Contains(claims.AccessLevels, level) {
			return nil
		}

		return &auth.AuthorizationError{
			Requirement: "access-level",
			Required:    []string{level},
			Actual:      claims.AccessLevels,
		}
	})
}
