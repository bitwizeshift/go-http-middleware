// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package fingerprint

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/bitwizeshift/go-http-middleware/httpserver/requestkey"
)

// ErrNoFingerprint indicates that a context carries no fingerprint.
var ErrNoFingerprint = errors.New("no fingerprint")

// Keyer returns a [cache.Keyer] that names the fingerprint carried by the
// request context. Each key has the form "fingerprint:" followed by the
// fingerprint.
//
// It returns an error wrapping [ErrNoFingerprint] if the context carries no
// fingerprint.
func Keyer() requestkey.Keyer {
	return keyer{}
}

type keyer struct{}

func (k keyer) Key(r *http.Request) (string, error) {
	fp, ok := From(r.Context())
	if !ok {
		return "", fmt.Errorf("fingerprint key: %w", ErrNoFingerprint)
	}
	return "fingerprint:" + fp, nil
}

var _ requestkey.Keyer = (*keyer)(nil)
