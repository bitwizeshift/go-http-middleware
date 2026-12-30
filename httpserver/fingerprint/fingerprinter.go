// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package fingerprint

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// ErrNoSource indicates that a [Fingerprinter] was built with no sources.
var ErrNoSource = errors.New("no fingerprint source")

// Fingerprinter computes the fingerprint of a request. A fingerprint is an
// opaque string. Two requests from the same client yield the same
// fingerprint.
type Fingerprinter interface {
	// Fingerprint returns the fingerprint of r, or an error if one cannot be
	// computed.
	Fingerprint(r *http.Request) (string, error)
}

// FingerprinterFunc is a function type that implements [Fingerprinter].
type FingerprinterFunc func(r *http.Request) (string, error)

// Fingerprint calls f.
func (f FingerprinterFunc) Fingerprint(r *http.Request) (string, error) {
	return f(r)
}

var _ Fingerprinter = (*FingerprinterFunc)(nil)

// SHA256 returns a [Fingerprinter] that reads each of sources in order and
// returns the SHA-256 digest of their values as lowercase hex.
//
// It returns the error of the first source that fails. It returns an error
// wrapping [ErrNoSource] if sources is empty.
func SHA256(sources ...Source) Fingerprinter {
	return sha256Fingerprinter(sources)
}

type sha256Fingerprinter []Source

func (sf sha256Fingerprinter) Fingerprint(r *http.Request) (string, error) {
	if len(sf) == 0 {
		return "", fmt.Errorf("sha256: %w", ErrNoSource)
	}

	hash := sha256.New()
	for _, source := range sf {
		value, err := source.Read(r)
		if err != nil {
			return "", err
		}
		_, _ = io.WriteString(hash, value)
		_, _ = io.WriteString(hash, separator)
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

var _ Fingerprinter = (*sha256Fingerprinter)(nil)
