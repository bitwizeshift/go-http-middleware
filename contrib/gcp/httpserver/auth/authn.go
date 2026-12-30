// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package auth

import (
	"net/http"

	gcpcred "github.com/bitwizeshift/go-http-middleware/contrib/gcp/httpserver/auth/cred"
	"github.com/bitwizeshift/go-http-middleware/httpserver/auth"
	"github.com/bitwizeshift/go-http-middleware/httpserver/auth/cred"
	"google.golang.org/api/idtoken"
)

// IAPClaims contains additional identity and access information
// established by IAP.
type IAPClaims struct {
	// Email is the authenticated account's email address.
	Email string

	// HostedDomain is the hosted domain of the account, if any.
	HostedDomain string

	// IdentitySource identifies the source of the identity.
	IdentitySource string

	// AccessLevels contains the access levels satisfied by the request.
	AccessLevels []string
}

// IAPClaimsFrom returns the IAP claims carried by subject and
// reports whether they are present.
func IAPClaimsFrom(subject auth.Subject) (IAPClaims, bool) {
	claims, ok := subject.Details.(IAPClaims)
	return claims, ok
}

// IAPAuthenticator authenticates a request that passed through IAP.
type IAPAuthenticator struct {
	// Audience is the audience the IAP JWT must name.
	Audience string

	// Validator validates the IAP JWT. It is [idtoken.Validate] if nil.
	Validator Validator
}

// Authenticate returns the [auth.Subject] that the IAP JWT of r attests, or
// an error wrapping [auth.ErrUnauthenticated] if r carries no valid IAP JWT.
func (a *IAPAuthenticator) Authenticate(r *http.Request) (auth.Subject, error) {
	verifier := &IDTokenVerifier{
		Audience:  a.Audience,
		Issuers:   []string{IAPIssuer},
		Validator: a.Validator,
	}

	credential, err := gcpcred.IAPAssertion().ReadCredential(r)
	if err != nil {
		return auth.Subject{}, &auth.AuthenticationError{Err: err}
	}

	payload, err := verifier.VerifyPayload(r.Context(), credential)
	if err != nil {
		return auth.Subject{}, err
	}

	return auth.Subject{
		ID:      payload.Subject,
		Details: a.claims(payload),
	}, nil
}

func (a *IAPAuthenticator) claims(payload *idtoken.Payload) IAPClaims {
	claims := payload.Claims

	email, _ := claims["email"].(string)
	domain, _ := claims["hd"].(string)
	source, _ := claims["identity_source"].(string)

	google, _ := claims["google"].(map[string]any)
	levels, _ := google["access_levels"].([]any)

	result := IAPClaims{
		Email:          email,
		HostedDomain:   domain,
		IdentitySource: source,
	}

	for _, value := range levels {
		if level, ok := value.(string); ok {
			result.AccessLevels = append(result.AccessLevels, level)
		}
	}

	return result
}

var _ auth.Authenticator = (*IAPAuthenticator)(nil)

// APIGatewayAuthenticator authenticates a request that passed through API
// Gateway.
type APIGatewayAuthenticator struct {
	// Audience is the audience the gateway ID token must name.
	Audience string

	// Validator validates the gateway ID token. It is [idtoken.Validate] if nil.
	Validator Validator
}

// Authenticate returns the [auth.Subject] of the end user that API Gateway
// forwards with r, or an error wrapping [auth.ErrUnauthenticated] if r does
// not carry a valid gateway ID token or carries no end-user claims.
func (a *APIGatewayAuthenticator) Authenticate(r *http.Request) (auth.Subject, error) {
	if _, err := a.gateway().Authenticate(r); err != nil {
		return auth.Subject{}, err
	}
	return a.user().Authenticate(r)
}

// gateway authenticates the ID token that API Gateway signs for itself.
func (a *APIGatewayAuthenticator) gateway() auth.Authenticator {
	verifier := &IDTokenVerifier{
		Audience:  a.Audience,
		Validator: a.Validator,
	}
	return auth.TokenAuthenticator(cred.Bearer(), verifier)
}

// user authenticates the end-user claims that API Gateway forwards.
func (a *APIGatewayAuthenticator) user() auth.Authenticator {
	return auth.TokenAuthenticator(gcpcred.APIGatewayUserInfo(), &UserInfoVerifier{})
}

var _ auth.Authenticator = (*APIGatewayAuthenticator)(nil)
