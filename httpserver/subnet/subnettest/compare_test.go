package subnettest_test

import (
	"net/netip"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/bitwizeshift/go-http-middleware/httpserver/subnet/subnettest"
)

func TestCompareAddrs(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		lhs  netip.Addr
		rhs  netip.Addr
		want bool
	}{
		{
			name: "SameAddress",
			lhs:  netip.MustParseAddr("192.0.2.10"),
			rhs:  netip.MustParseAddr("192.0.2.10"),
			want: true,
		}, {
			name: "DifferentAddress",
			lhs:  netip.MustParseAddr("192.0.2.10"),
			rhs:  netip.MustParseAddr("198.51.100.1"),
			want: false,
		}, {
			name: "ZeroAddresses",
			lhs:  netip.Addr{},
			rhs:  netip.Addr{},
			want: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := subnettest.CompareAddrs()
			lhs, rhs := tc.lhs, tc.rhs

			// Act
			equal := cmp.Equal(lhs, rhs, sut)

			// Assert
			if got, want := equal, tc.want; !cmp.Equal(got, want) {
				t.Errorf("CompareAddrs(...) = %v, want %v", got, want)
			}
		})
	}
}

func TestComparePrefixes(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		lhs  netip.Prefix
		rhs  netip.Prefix
		want bool
	}{
		{
			name: "SamePrefix",
			lhs:  netip.MustParsePrefix("192.0.2.0/24"),
			rhs:  netip.MustParsePrefix("192.0.2.0/24"),
			want: true,
		}, {
			name: "DifferentPrefixLengths",
			lhs:  netip.MustParsePrefix("192.0.2.0/24"),
			rhs:  netip.MustParsePrefix("192.0.2.0/25"),
			want: false,
		}, {
			name: "ZeroPrefix",
			lhs:  netip.Prefix{},
			rhs:  netip.Prefix{},
			want: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := subnettest.ComparePrefixes()
			lhs, rhs := tc.lhs, tc.rhs

			// Act
			equal := cmp.Equal(lhs, rhs, sut)

			// Assert
			if got, want := equal, tc.want; !cmp.Equal(got, want) {
				t.Errorf("ComparePrefixes(...) = %v, want %v", got, want)
			}
		})
	}
}
