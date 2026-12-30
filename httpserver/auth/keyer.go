// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package auth

import (
	"fmt"
	"net/http"

	"github.com/bitwizeshift/go-http-middleware/httpserver/requestkey"
)

// SubjectKeyer returns a [requestkey.Keyer] that determiens the ID of the
// [Subject] that the request context carries. Each key has the form "subject:"
// followed by the ID.
//
// It returns an error wrapping [ErrUnauthenticated] if the context
// carries no [Subject], or if the Subject has an empty ID.
func SubjectKeyer() requestkey.Keyer {
	return subjectKeyer{}
}

type subjectKeyer struct{}

func (sk subjectKeyer) Key(r *http.Request) (string, error) {
	subject, ok := SubjectFrom(r.Context())
	if !ok || subject.ID == "" {
		return "", fmt.Errorf("subject key: %w", ErrUnauthenticated)
	}
	return "subject:" + subject.ID, nil
}

var _ requestkey.Keyer = (*subjectKeyer)(nil)
