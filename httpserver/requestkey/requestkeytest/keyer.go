// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package requestkeytest

import (
	"net/http"

	"github.com/bitwizeshift/go-http-middleware/httpserver/requestkey"
)

// FixedKeyer returns a [cache.Keyer] that names every request key.
func FixedKeyer(key string) requestkey.Keyer {
	return keyer{key: key}
}

type keyer struct {
	key string
}

func (k keyer) Key(*http.Request) (string, error) {
	return k.key, nil
}

var _ requestkey.Keyer = (*keyer)(nil)

// ErrKeyer returns a [cache.Keyer] that names no request, and fails with err.
func ErrKeyer(err error) requestkey.Keyer {
	return errKeyer{err: err}
}

type errKeyer struct {
	err error
}

func (ek errKeyer) Key(*http.Request) (string, error) {
	return "", ek.err
}

var _ requestkey.Keyer = (*errKeyer)(nil)
