// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package encodingtest

import (
	"github.com/google/go-cmp/cmp"

	"github.com/bitwizeshift/go-http-middleware/httpserver/encoding"
)

// CompareCodings returns a [cmp.Option] that compares two [encoding.Encoding]
// by Name, which is what identifies a coding on the wire.
func CompareCodings() cmp.Option {
	return cmp.Comparer(func(lhs, rhs encoding.Encoding) bool {
		return lhs.Name == rhs.Name
	})
}
