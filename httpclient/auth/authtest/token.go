// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package authtest

import (
	"context"
	"sync"

	"github.com/bitwizeshift/go-http-middleware/httpclient/auth"
)

// ErrTokenSource returns an [auth.TokenSource] that returns err for every call.
func ErrTokenSource(err error) auth.TokenSource {
	return auth.TokenSourceFunc(func(context.Context) (auth.Token, error) {
		return auth.Token{}, err
	})
}

// SequenceTokenSource returns an [auth.TokenSource] that returns the n-th token
// in tokens for the n-th call. Every later call returns the last token. It
// panics when tokens is empty.
func SequenceTokenSource(tokens ...auth.Token) auth.TokenSource {
	if len(tokens) == 0 {
		panic("authtest.SequenceTokenSource: no tokens")
	}
	return &sequenceTokenSource{tokens: tokens}
}

type sequenceTokenSource struct {
	mu     sync.Mutex
	tokens []auth.Token
	next   int
}

func (s *sequenceTokenSource) Token(context.Context) (auth.Token, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	token := s.tokens[min(s.next, len(s.tokens)-1)]
	s.next++
	return token, nil
}

var _ auth.TokenSource = (*sequenceTokenSource)(nil)
