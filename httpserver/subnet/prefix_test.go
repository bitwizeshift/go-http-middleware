package subnet_test

import (
	"net/netip"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/bitwizeshift/go-http-middleware/httpserver/subnet"
	"github.com/bitwizeshift/go-http-middleware/httpserver/subnet/subnettest"
)

// recoverError returns the error that f panics with, or nil if f does not panic
// with an error.
func recoverError(t *testing.T, f func()) (err error) {
	t.Helper()
	defer func() {
		err, _ = recover().(error)
	}()
	f()
	return nil
}

func TestParsePrefixes(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		cidrs   []string
		want    []netip.Prefix
		wantErr error
	}{
		{
			name:  "IPv4",
			cidrs: []string{"10.0.0.0/8", "192.168.0.0/16"},
			want: []netip.Prefix{
				netip.MustParsePrefix("10.0.0.0/8"),
				netip.MustParsePrefix("192.168.0.0/16"),
			},
			wantErr: nil,
		}, {
			name:    "IPv6",
			cidrs:   []string{"2001:db8::/32"},
			want:    []netip.Prefix{netip.MustParsePrefix("2001:db8::/32")},
			wantErr: nil,
		}, {
			name:    "EntryWithoutPrefixLength",
			cidrs:   []string{"10.0.0.0/8", "192.0.2.10"},
			want:    nil,
			wantErr: subnet.ErrBadPrefix,
		}, {
			name:    "EntryIsNotAddress",
			cidrs:   []string{"bogus/8"},
			want:    nil,
			wantErr: subnet.ErrBadPrefix,
		}, {
			name:    "NoAddress",
			cidrs:   nil,
			want:    nil,
			wantErr: nil,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			cidrs := tc.cidrs
			opts := cmp.Options{subnettest.ComparePrefixes(), cmpopts.EquateEmpty()}

			// Act
			prefixes, err := subnet.ParsePrefixes(cidrs...)

			// Assert
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("ParsePrefixes(...) = %v, want %v", got, want)
			}
			if got, want := prefixes, tc.want; !cmp.Equal(got, want, opts) {
				t.Errorf("ParsePrefixes(...) = %v, want %v; diff:\n%s", got, want, cmp.Diff(want, got, opts))
			}
		})
	}
}

func TestMustParsePrefixes_ValidCIDRs_ReturnsPrefixes(t *testing.T) {
	t.Parallel()

	// Arrange
	cidrs := []string{"10.0.0.0/8", "2001:db8::/32"}
	wantPrefixes := []netip.Prefix{
		netip.MustParsePrefix("10.0.0.0/8"),
		netip.MustParsePrefix("2001:db8::/32"),
	}
	opts := cmp.Options{subnettest.ComparePrefixes()}

	// Act
	prefixes := subnet.MustParsePrefixes(cidrs...)

	// Assert
	if got, want := prefixes, wantPrefixes; !cmp.Equal(got, want, opts) {
		t.Errorf("MustParsePrefixes(...) = %v, want %v; diff:\n%s", got, want, cmp.Diff(want, got, opts))
	}
}

func TestMustParsePrefixes_InvalidCIDR_Panics(t *testing.T) {
	t.Parallel()

	// Arrange
	cidrs := []string{"192.0.2.10"}

	// Act
	err := recoverError(t, func() { subnet.MustParsePrefixes(cidrs...) })

	// Assert
	if got, want := err, subnet.ErrBadPrefix; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("MustParsePrefixes(...) = %v, want %v", got, want)
	}
}
