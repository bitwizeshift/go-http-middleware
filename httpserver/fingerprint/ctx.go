// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package fingerprint

import "context"

type ctxKey int

const (
	ctxKeyFingerprint ctxKey = iota
)

// WithFingerprint returns a copy of ctx carrying fp.
func WithFingerprint(ctx context.Context, fp string) context.Context {
	return context.WithValue(ctx, ctxKeyFingerprint, fp)
}

// From returns the fingerprint carried by ctx and reports whether
// one is present.
func From(ctx context.Context) (string, bool) {
	fp, ok := ctx.Value(ctxKeyFingerprint).(string)
	return fp, ok
}
