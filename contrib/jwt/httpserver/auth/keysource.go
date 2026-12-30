// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package auth

import (
	"context"
	"errors"
	"fmt"
	"maps"
)

// ErrUnknownKey indicates that a [KeySource] holds no key for a requested key
// ID.
var ErrUnknownKey = errors.New("unknown key")

// KeySource resolves the key that verifies a token signature.
type KeySource interface {
	// Key returns the verification key identified by kid, or an error wrapping
	// [ErrUnknownKey] if it holds no such key.
	//
	// The key returned must be a valid entry to pass to a [jwt.Keyfunc].
	Key(ctx context.Context, kid string) (any, error)
}

// KeySourceFunc is a function type that implements [KeySource].
type KeySourceFunc func(ctx context.Context, kid string) (any, error)

// Key calls f.
func (f KeySourceFunc) Key(ctx context.Context, kid string) (any, error) {
	return f(ctx, kid)
}

var _ KeySource = (*KeySourceFunc)(nil)

// StaticKeys returns a [KeySource] holding a fixed set of keys indexed by key
// ID. A request for the empty key ID resolves only when keys holds exactly one
// entry.
func StaticKeys(keys map[string]any) KeySource {
	return staticKeySource(maps.Clone(keys))
}

type staticKeySource map[string]any

func (sks staticKeySource) Key(_ context.Context, kid string) (any, error) {
	if kid == "" && len(sks) == 1 {
		for _, key := range sks {
			return key, nil
		}
	}
	key, ok := sks[kid]
	if !ok {
		return nil, fmt.Errorf("%q: %w", kid, ErrUnknownKey)
	}
	return key, nil
}

var _ KeySource = (*staticKeySource)(nil)
