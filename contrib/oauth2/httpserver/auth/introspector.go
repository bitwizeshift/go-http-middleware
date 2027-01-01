// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package auth

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/bitwizeshift/go-http-middleware/httpserver/auth"
	"github.com/bitwizeshift/go-http-middleware/internal/httpdefault"
)

// ErrStatus indicates that an introspection endpoint responded with a status
// other than [http.StatusOK].
var ErrStatus = errors.New("unexpected status")

// TokenInfo describes the result of token introspection, as RFC 7662 section
// 2.2 defines it. Fields will contain the zero value if a response omits it.
type TokenInfo struct {
	// Active reports whether the token is currently valid.
	Active bool `json:"active"`

	// Subject identifies the entity that authorized the token.
	Subject string `json:"sub"`

	// Scope is the space-delimited list of scopes that the token conveys.
	Scope string `json:"scope"`

	// ClientID identifies the client that requested the token.
	ClientID string `json:"client_id"`

	// Issuer identifies the authorization server that issued the token.
	Issuer string `json:"iss"`

	// Audience are the recipients that the token is intended for.
	Audience []string `json:"aud"`

	// Expires is the time at which the token expires, in seconds since the Unix
	// epoch.
	Expires int64 `json:"exp"`
}

// TokenInfoFrom returns the [TokenInfo] carried by subject and reports whether
// it is present.
func TokenInfoFrom(subject auth.Subject) (TokenInfo, bool) {
	info, ok := subject.Details.(TokenInfo)
	return info, ok
}

// UnmarshalJSON decodes an introspection response into t, or returns an error
// if data is not a valid response. The "aud" member can be a single string or a
// list of strings.
func (t *TokenInfo) UnmarshalJSON(data []byte) error {
	type alias TokenInfo // alias has no methods, which prevents recursion

	raw := struct {
		*alias
		Audience singleOrSlice[string] `json:"aud"`
	}{alias: (*alias)(t)}

	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	t.Audience = raw.Audience
	return nil
}

var _ json.Unmarshaler = (*TokenInfo)(nil)

// singleOrSlice is either a single value or a slice value in JSON.
type singleOrSlice[T any] []T

// UnmarshalJSON decodes a single value or a list of values.
func (a *singleOrSlice[T]) UnmarshalJSON(data []byte) error {
	var slice []T
	if err := json.Unmarshal(data, &slice); err == nil {
		*a = slice
		return nil
	}

	var single T
	if err := json.Unmarshal(data, &single); err != nil {
		return err
	}

	*a = singleOrSlice[T]{single}
	return nil
}

var _ json.Unmarshaler = (*singleOrSlice[string])(nil)

// Introspector retrieves information about an OAuth access token.
type Introspector interface {
	// Introspect returns the [TokenInfo] of token, or an error if the
	// introspection does not complete. A token that is not valid is a completed
	// introspection, and its [TokenInfo] is not active.
	Introspect(ctx context.Context, token string) (TokenInfo, error)
}

// IntrospectorFunc is a function type that implements [Introspector].
type IntrospectorFunc func(context.Context, string) (TokenInfo, error)

// Introspect calls f.
func (f IntrospectorFunc) Introspect(ctx context.Context, token string) (TokenInfo, error) {
	return f(ctx, token)
}

var _ Introspector = (*IntrospectorFunc)(nil)

// HTTPIntrospector queries an OAuth token introspection endpoint, as RFC 7662
// defines it.
type HTTPIntrospector struct {
	// Endpoint is the URL of the introspection endpoint.
	Endpoint string

	// ClientID and ClientSecret are the credentials that authenticate this
	// server to the endpoint. Each request sends them with HTTP Basic
	// authentication.
	ClientID     string
	ClientSecret string

	// Client sends the requests. It is [http.DefaultClient] if nil.
	Client *http.Client
}

// Introspect sends token to the endpoint and returns the [TokenInfo] of the
// response.
//
// It returns an error wrapping [ErrStatus] if the response status is not
// [http.StatusOK]. It also returns an error if the request fails or if the
// response does not decode.
func (i *HTTPIntrospector) Introspect(ctx context.Context, token string) (TokenInfo, error) {
	form := url.Values{
		"token":           {token},
		"token_type_hint": {"access_token"},
	}

	req, err := http.NewRequestWithContext(
		ctx, http.MethodPost, i.Endpoint,
		strings.NewReader(form.Encode()),
	)
	if err != nil {
		return TokenInfo{}, err
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	req.SetBasicAuth(
		url.QueryEscape(i.ClientID),
		url.QueryEscape(i.ClientSecret),
	)

	client := i.Client
	if client == nil {
		client = httpdefault.Client()
	}
	resp, err := client.Do(req)
	if err != nil {
		return TokenInfo{}, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return TokenInfo{}, fmt.Errorf("introspection: %w: %d", ErrStatus, resp.StatusCode)
	}

	var info TokenInfo
	err = json.UnmarshalRead(resp.Body, &info)
	return info, err
}

var _ Introspector = (*HTTPIntrospector)(nil)
