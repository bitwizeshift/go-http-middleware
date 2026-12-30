// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package encoding

import "context"

type ctxKey int

const (
	ctxOriginalContentLength ctxKey = iota
)

// withOriginalContentLength returns a new context with the original content
// length set.
func withOriginalContentLength(ctx context.Context, size int64) context.Context {
	return context.WithValue(ctx, ctxOriginalContentLength, size)
}

// UntransformedContentLength returns the original content length of the
// request, if it was set in the context. The boolean indicates whether the
// value was present.
//
// This field will always be present if the [DecodeRequest] middleware was used.
func UntransformedContentLength(ctx context.Context) (int64, bool) {
	size, ok := ctx.Value(ctxOriginalContentLength).(int64)
	return size, ok
}
