// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package subnet

import (
	"fmt"
	"net/netip"
	"slices"
)

// ParsePrefixes returns the prefixes denoted by cidrs, each in the notation
// accepted by [net/netip.ParsePrefix]. It returns an error wrapping
// [ErrBadPrefix] that names the first entry that does not denote a prefix, and
// returns no prefixes when cidrs is empty.
func ParsePrefixes(cidrs ...string) ([]netip.Prefix, error) {
	prefixes := make([]netip.Prefix, 0, len(cidrs))
	for _, cidr := range cidrs {
		prefix, err := netip.ParsePrefix(cidr)
		if err != nil {
			return nil, fmt.Errorf("prefix %q: %w: %w", cidr, ErrBadPrefix, err)
		}
		prefixes = append(prefixes, prefix)
	}
	return prefixes, nil
}

// MustParsePrefixes returns the prefixes denoted by cidrs, and panics with an
// error wrapping [ErrBadPrefix] if any entry does not denote a prefix. It is
// intended for prefixes fixed at compile time, such as package-level variables.
func MustParsePrefixes(cidrs ...string) []netip.Prefix {
	prefixes, err := ParsePrefixes(cidrs...)
	if err != nil {
		panic(err)
	}
	return prefixes
}

// contains reports whether addr lies within any of prefixes. It reports false
// when prefixes is empty.
func contains(prefixes []netip.Prefix, addr netip.Addr) bool {
	return slices.ContainsFunc(prefixes, func(prefix netip.Prefix) bool {
		return prefix.Contains(addr)
	})
}

// normalize removes the IPv4-in-IPv6 wrapping and the zone from addr, neither
// of which [net/netip.Prefix.Contains] admits.
func normalize(addr netip.Addr) netip.Addr {
	return addr.Unmap().WithZone("")
}
