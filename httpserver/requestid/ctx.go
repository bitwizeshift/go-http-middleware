// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package requestid

import "context"

type ctxKey int

const (
	ctxKeyRequestID ctxKey = iota
)

// FromContext returns the request ID that [Generate], [RetrieveID], or
// [RetreiveOrGenerateID] put into ctx. The second return value reports whether
// ctx holds a request ID.
func FromContext(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(ctxKeyRequestID).(string)
	return id, ok
}
