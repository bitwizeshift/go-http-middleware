// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package auth

import "context"

type ctxKey int

const (
	ctxKeySubject ctxKey = iota
)

// WithSubject returns a copy of ctx carrying subject, which [SubjectFrom]
// retrieves.
func WithSubject(ctx context.Context, subject Subject) context.Context {
	return context.WithValue(ctx, ctxKeySubject, subject)
}

// SubjectFrom returns the [Subject] carried by ctx and reports whether one is
// present.
func SubjectFrom(ctx context.Context) (Subject, bool) {
	subject, ok := ctx.Value(ctxKeySubject).(Subject)
	return subject, ok
}
