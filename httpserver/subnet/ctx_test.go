package subnet_test

import (
	"context"
	"net/netip"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/bitwizeshift/go-http-middleware/httpserver/subnet"
	"github.com/bitwizeshift/go-http-middleware/httpserver/subnet/subnettest"
)

func TestAddrFrom(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		ctx    context.Context
		want   netip.Addr
		wantOK bool
	}{
		{
			name:   "ContextWithAddress",
			ctx:    subnet.WithAddr(context.Background(), netip.MustParseAddr("192.0.2.10")),
			want:   netip.MustParseAddr("192.0.2.10"),
			wantOK: true,
		}, {
			name:   "ContextWithZeroAddress",
			ctx:    subnet.WithAddr(context.Background(), netip.Addr{}),
			want:   netip.Addr{},
			wantOK: true,
		}, {
			name:   "ContextWithNoAddress",
			ctx:    context.Background(),
			want:   netip.Addr{},
			wantOK: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			ctx := tc.ctx

			// Act
			addr, ok := subnet.AddrFrom(ctx)

			// Assert
			if got, want := ok, tc.wantOK; !cmp.Equal(got, want) {
				t.Fatalf("AddrFrom(...) = %v, want %v", got, want)
			}
			if got, want := addr, tc.want; !cmp.Equal(got, want, subnettest.CompareAddrs()) {
				t.Errorf("AddrFrom(...) = %v, want %v", got, want)
			}
		})
	}
}
