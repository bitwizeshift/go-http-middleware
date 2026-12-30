// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package authtest

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"testing"
	"time"

	"google.golang.org/api/idtoken"

	"github.com/bitwizeshift/go-http-middleware/contrib/gcp/httpserver/auth"
)

// googleIssuer is the issuer of ID tokens minted for Google accounts.
const googleIssuer = "https://accounts.google.com"

// IDTokenVerifier returns an [auth.IDTokenVerifier] that accepts every
// credential as payload, and accepts the issuer that payload names.
func IDTokenVerifier(payload *idtoken.Payload) *auth.IDTokenVerifier {
	return &auth.IDTokenVerifier{
		Issuers:   []string{payload.Issuer},
		Validator: fixedValidator{payload: payload},
	}
}

// ErrIDTokenVerifier returns an [auth.IDTokenVerifier] that rejects every
// credential with err.
func ErrIDTokenVerifier(err error) *auth.IDTokenVerifier {
	return &auth.IDTokenVerifier{
		Validator: errValidator{err: err},
	}
}

// IAPAuthenticator returns an [auth.IAPAuthenticator] that accepts every IAP
// JWT as payload. The authenticator still checks the issuer of payload.
func IAPAuthenticator(payload *idtoken.Payload) *auth.IAPAuthenticator {
	return &auth.IAPAuthenticator{
		Validator: fixedValidator{payload: payload},
	}
}

// ErrIAPAuthenticator returns an [auth.IAPAuthenticator] that rejects every
// IAP JWT with err.
func ErrIAPAuthenticator(err error) *auth.IAPAuthenticator {
	return &auth.IAPAuthenticator{
		Validator: errValidator{err: err},
	}
}

// APIGatewayAuthenticator returns an [auth.APIGatewayAuthenticator] that
// accepts every gateway ID token as payload. The authenticator still checks
// the issuer of payload.
func APIGatewayAuthenticator(payload *idtoken.Payload) *auth.APIGatewayAuthenticator {
	return &auth.APIGatewayAuthenticator{
		Validator: fixedValidator{payload: payload},
	}
}

// ErrAPIGatewayAuthenticator returns an [auth.APIGatewayAuthenticator] that
// rejects every gateway ID token with err.
func ErrAPIGatewayAuthenticator(err error) *auth.APIGatewayAuthenticator {
	return &auth.APIGatewayAuthenticator{
		Validator: errValidator{err: err},
	}
}

// IAPPayload returns an [idtoken.Payload] issued by IAP for sub that expires
// one hour from now.
func IAPPayload(sub string) *idtoken.Payload {
	return payload(auth.IAPIssuer, sub)
}

// GooglePayload returns an [idtoken.Payload] issued by Google accounts for
// sub that expires one hour from now.
func GooglePayload(sub string) *idtoken.Payload {
	return payload(googleIssuer, sub)
}

func payload(issuer, sub string) *idtoken.Payload {
	now := time.Now()
	return &idtoken.Payload{
		Issuer:   issuer,
		Subject:  sub,
		IssuedAt: now.Unix(),
		Expires:  now.Add(time.Hour).Unix(),
	}
}

// UserInfo returns claims encoded as API Gateway attaches them to a request.
func UserInfo(t testing.TB, claims map[string]any) string {
	t.Helper()

	raw, err := json.Marshal(claims)
	if err != nil {
		t.Fatalf("json.Marshal(...) = %v, want nil", err)
	}
	return base64.RawURLEncoding.EncodeToString(raw)
}

// fixedValidator returns one payload for every token.
type fixedValidator struct {
	payload *idtoken.Payload
}

func (fv fixedValidator) Validate(context.Context, string, string) (*idtoken.Payload, error) {
	return fv.payload, nil
}

var _ auth.Validator = (*fixedValidator)(nil)

// errValidator rejects every token with one error.
type errValidator struct {
	err error
}

func (ev errValidator) Validate(context.Context, string, string) (*idtoken.Payload, error) {
	return nil, ev.err
}

var _ auth.Validator = (*errValidator)(nil)
