// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package auth

import (
	"context"
	"errors"
	"sync"
	"time"
)

// ErrEmptyAuthToken is an error returned when a TokenSource returns an empty
// string.
var ErrEmptyAuthToken = errors.New("empty authentication token")

// Token is a credential with an optional expiration time.
type Token struct {
	Value  string
	Expiry time.Time
}

// TokenSource supplies authentication tokens.
type TokenSource interface {
	// Token returns a token or an error if acquisition fails.
	Token(ctx context.Context) (Token, error)
}

// TokenSourceFunc adapts a function to [TokenSource].
type TokenSourceFunc func(context.Context) (Token, error)

// Token calls f.
func (f TokenSourceFunc) Token(ctx context.Context) (Token, error) {
	return f(ctx)
}

var _ TokenSource = (*TokenSourceFunc)(nil)

// FixedToken returns a [TokenSource] that has a fixed token value that doesn't
// indicate an expiry.
func FixedToken(token string) TokenSource {
	return TokenSourceFunc(func(context.Context) (Token, error) {
		return Token{Value: token}, nil
	})
}

// ReuseTokenSource returns a source that reuses tokens until expiry.
// Tokens without an expiry are reused indefinitely.
func ReuseTokenSource(source TokenSource) TokenSource {
	return &reuseTokenSource{source: source}
}

type reuseTokenSource struct {
	source TokenSource
	mu     sync.Mutex
	token  Token
}

func (s *reuseTokenSource) Token(ctx context.Context) (Token, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.token.Value != "" && (s.token.Expiry.IsZero() || time.Now().Before(s.token.Expiry)) {
		return s.token, nil
	}

	token, err := s.source.Token(ctx)
	if err != nil {
		return Token{}, err
	}

	if token.Value == "" {
		return Token{}, ErrEmptyAuthToken
	}

	s.token = token
	return token, nil
}

var _ TokenSource = (*reuseTokenSource)(nil)
