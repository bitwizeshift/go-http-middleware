// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package auth

import (
	"context"
	"strings"

	"github.com/golang-jwt/jwt/v5"

	"github.com/bitwizeshift/go-http-middleware/httpserver/auth"
	"github.com/bitwizeshift/go-http-middleware/httpserver/auth/cred"
)

// ClaimsFrom returns the verified JWT claims carried by subject
// and reports whether they are present.
func ClaimsFrom(subject auth.Subject) (jwt.MapClaims, bool) {
	claims, ok := subject.Details.(jwt.MapClaims)
	return claims, ok
}

// Verifier validates serialized JSON Web Tokens against the keys of a
// [KeySource].
type Verifier struct {
	source KeySource
	parser *jwt.Parser
}

// NewVerifier returns a [Verifier] that resolves signing keys from source and
// applies opts.
//
// A token is accepted only if it is signed by a key that source resolves for
// the token's "kid" header and it satisfies every claim constraint imposed by
// opts. Tokens must carry an "exp" claim. Unless [WithAlgorithms] restricts
// them, any algorithm returned by [jwt.GetAlgorithms] is accepted.
func NewVerifier(source KeySource, opts ...jwt.ParserOption) *Verifier {
	return &Verifier{
		source: source,
		parser: jwt.NewParser(append(opts, jwt.WithExpirationRequired())...),
	}
}

// Verify returns the [auth.Subject] that credential attests, or an
// [auth.AuthenticationError] if credential is not a valid token.
//
// The "sub" claim becomes the subject ID, and is empty if the token omits it.
// The "scope" claim becomes the subject scopes, and is empty if the token
// conveys none. Claims that neither field models are reached with
// [Verifier.VerifyInto].
func (v *Verifier) Verify(ctx context.Context, credential cred.Credential) (auth.Subject, error) {
	claims := jwt.MapClaims{}
	if err := v.verify(ctx, credential, claims); err != nil {
		return auth.Subject{}, err
	}
	return auth.Subject{
		ID:      v.id(claims),
		Scopes:  v.scopes(claims),
		Details: claims,
	}, nil
}

var _ auth.Verifier = (*Verifier)(nil)

// VerifyInto verifies credential and decodes it into claims, which the caller
// allocates. It returns an [auth.AuthenticationError] if credential is not a
// valid token, in which case claims is left untouched.
//
// Callers use this to reach token detail that an [auth.Subject] does not model,
// by supplying a type that embeds [jwt.RegisteredClaims].
func (v *Verifier) VerifyInto(ctx context.Context, credential cred.Credential, claims jwt.Claims) error {
	if err := v.verify(ctx, credential, jwt.MapClaims{}); err != nil {
		return err
	}

	// Decoding unverified is safe only because the same string just passed
	// verification above; this pass exists to fill claims, not to check it.
	if _, _, err := v.parser.ParseUnverified(string(credential), claims); err != nil {
		return &auth.AuthenticationError{Err: err}
	}
	return nil
}

// verify decodes credential into claims only as far as needed to establish that
// its signature and registered claims are valid. [jwt.Parser.ParseWithClaims]
// populates claims before it reports a signature failure, so callers that hold
// the decoded value pass a throwaway here and decode again once this returns.
func (v *Verifier) verify(ctx context.Context, credential cred.Credential, claims jwt.Claims) error {
	keyFunc := func(token *jwt.Token) (any, error) {
		kid, _ := token.Header["kid"].(string)
		return v.source.Key(ctx, kid)
	}

	if _, err := v.parser.ParseWithClaims(string(credential), claims, keyFunc); err != nil {
		return &auth.AuthenticationError{Err: err}
	}
	return nil
}

func (v *Verifier) id(claims jwt.MapClaims) string {
	subject, err := claims.GetSubject()
	if err != nil {
		return ""
	}
	return subject
}

// scopes reads the "scope" claim as the space-delimited list defined by RFC
// 8693, falling back to the "scp" claim as a list of strings.
func (v *Verifier) scopes(claims jwt.MapClaims) []string {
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
