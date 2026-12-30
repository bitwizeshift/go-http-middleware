// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package auth

import (
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/bitwizeshift/go-http-middleware/httpserver/auth"
)

// RequireAnyClaim returns an [auth.Authorizer] that admits a subject whose
// named string claim matches one of values.
func RequireAnyClaim(name string, values ...string) auth.Authorizer {
	return auth.AuthorizerFunc(func(_ *http.Request, subject auth.Subject) error {
		claims, _ := ClaimsFrom(subject)
		value, ok := claims[name].(string)

		if ok && slices.Contains(values, value) {
			return nil
		}

		var actual []string
		if ok {
			actual = []string{value}
		}

		return &auth.AuthorizationError{
			Requirement: "claim:" + name,
			Required:    values,
			Actual:      actual,
		}
	})
}

// RequireAllClaims returns an [auth.Authorizer] that admits a subject whose
// named string array contains all of values. It admits every subject when
// values is empty.
func RequireAllClaims(name string, values ...string) auth.Authorizer {
	return auth.AuthorizerFunc(func(_ *http.Request, subject auth.Subject) error {
		claims, _ := ClaimsFrom(subject)
		actual := stringSlice(claims[name])

		for _, value := range values {
			if !slices.Contains(actual, value) {
				return &auth.AuthorizationError{
					Requirement: "claim:" + name,
					Required:    values,
					Actual:      actual,
				}
			}
		}
		return nil
	})
}

// stringSlice returns value as a slice of strings, or nil if value is not an
// array that contains only strings.
func stringSlice(value any) []string {
	switch values := value.(type) {
	case []string:
		return values
	case []any:
		result := make([]string, 0, len(values))
		for _, value := range values {
			s, ok := value.(string)
			if !ok {
				return nil
			}
			result = append(result, s)
		}
		return result
	default:
		return nil
	}
}

// RequireIssuer returns an [auth.Authorizer] that admits JWTs issued by one of
// issuers.
func RequireIssuer(issuers ...string) auth.Authorizer {
	return RequireAnyClaim("iss", issuers...)
}

// RequireAudience returns an [auth.Authorizer] that admits JWTs
// naming at least one of audiences.
func RequireAudience(audiences ...string) auth.Authorizer {
	return auth.AuthorizerFunc(func(_ *http.Request, subject auth.Subject) error {
		claims, _ := ClaimsFrom(subject)
		actual, err := claims.GetAudience()

		if err == nil {
			for _, audience := range audiences {
				if audience != "" && slices.Contains(actual, audience) {
					return nil
				}
			}
		}

		return &auth.AuthorizationError{
			Requirement: "audience",
			Required:    audiences,
			Actual:      actual,
		}
	})
}

// RequireBoolClaim returns an [auth.Authorizer] that admits a subject
// whose named boolean claim equals value.
func RequireBoolClaim(name string, value bool) auth.Authorizer {
	return auth.AuthorizerFunc(func(_ *http.Request, subject auth.Subject) error {
		claims, _ := ClaimsFrom(subject)
		actual, ok := claims[name].(bool)

		if ok && actual == value {
			return nil
		}

		var values []string
		if ok {
			values = []string{strconv.FormatBool(actual)}
		}

		return &auth.AuthorizationError{
			Requirement: "claim:" + name,
			Required:    []string{strconv.FormatBool(value)},
			Actual:      values,
		}
	})
}

// RequireMaxTokenAge returns an [auth.Authorizer] that admits a subject whose
// JWT was issued no more than maxAge ago. Tokens with a missing, malformed, or
// future issued-at claim are refused. A non-positive maxAge refuses every
// request.
func RequireMaxTokenAge(maxAge time.Duration) auth.Authorizer {
	return auth.AuthorizerFunc(func(_ *http.Request, subject auth.Subject) error {
		claims, _ := ClaimsFrom(subject)
		issuedAt, err := claims.GetIssuedAt()

		var actual []string
		if err == nil && issuedAt != nil {
			age := time.Since(issuedAt.Time)
			if maxAge > 0 && age >= 0 && age <= maxAge {
				return nil
			}
			actual = []string{age.String()}
		}

		return &auth.AuthorizationError{
			Requirement: "token-age",
			Required:    []string{maxAge.String()},
			Actual:      actual,
		}
	})
}
