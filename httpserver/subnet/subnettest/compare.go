// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package subnettest

import (
	"net/netip"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

// CompareAddrs returns a [cmp.Option] that compares [net/netip.Addr] values by
// equality.
//
//go:fix inline
func CompareAddrs() cmp.Option {
	return cmpopts.EquateComparable(netip.Addr{})
}

// ComparePrefixes returns a [cmp.Option] that compares [net/netip.Prefix]
// values by equality.
//
//go:fix inline
func ComparePrefixes() cmp.Option {
	return cmpopts.EquateComparable(netip.Prefix{})
}
