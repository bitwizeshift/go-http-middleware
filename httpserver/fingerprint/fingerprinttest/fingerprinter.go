// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package fingerprinttest

import (
	"net/http"

	"github.com/bitwizeshift/go-http-middleware/httpserver/fingerprint"
)

// FixedFingerprinter returns a [fingerprint.FixedFingerprinter] that yields fp for every
// request.
func FixedFingerprinter(fp string) fingerprint.Fingerprinter {
	return fixedFingerprinter{fp: fp}
}

type fixedFingerprinter struct {
	fp string
}

func (ff fixedFingerprinter) Fingerprint(*http.Request) (string, error) {
	return ff.fp, nil
}

var _ fingerprint.Fingerprinter = (*fixedFingerprinter)(nil)

// ErrFingerprinter returns a [fingerprint.Fingerprinter] that fails every
// request with err.
func ErrFingerprinter(err error) fingerprint.Fingerprinter {
	return errFingerprinter{err: err}
}

type errFingerprinter struct {
	err error
}

func (ef errFingerprinter) Fingerprint(*http.Request) (string, error) {
	return "", ef.err
}

var _ fingerprint.Fingerprinter = (*errFingerprinter)(nil)

// FixedSource returns a [fingerprint.FixedSource] that yields value for every request.
func FixedSource(value string) fingerprint.Source {
	return fixedSource{value: value}
}

type fixedSource struct {
	value string
}

func (fs fixedSource) Read(*http.Request) (string, error) {
	return fs.value, nil
}

var _ fingerprint.Source = (*fixedSource)(nil)

// ErrSource returns a [fingerprint.Source] that fails every request with err.
func ErrSource(err error) fingerprint.Source {
	return errSource{err: err}
}

type errSource struct {
	err error
}

func (es errSource) Read(*http.Request) (string, error) {
	return "", es.err
}

var _ fingerprint.Source = (*errSource)(nil)
