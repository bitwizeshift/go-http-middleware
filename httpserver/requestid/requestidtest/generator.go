// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package requestidtest

import (
	"github.com/bitwizeshift/go-http-middleware/httpserver/requestid"
)

// FixedGenerator returns a [telemetry.IDGenerator] that returns id on every
// call.
func FixedGenerator(id string) requestid.Generator {
	return fixedGenerator{id: id}
}

type fixedGenerator struct {
	id string
}

func (fg fixedGenerator) GenerateID() string {
	return fg.id
}

var _ requestid.Generator = (*fixedGenerator)(nil)
