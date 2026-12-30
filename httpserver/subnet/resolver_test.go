package subnet_test

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/bitwizeshift/go-http-middleware/httpserver/subnet"
	"github.com/bitwizeshift/go-http-middleware/httpserver/subnet/subnettest"
)

// requestTo returns a request to path that arrived on a connection from
// remoteAddr.
func requestTo(path, remoteAddr string) *http.Request {
	r := httptest.NewRequest(http.MethodGet, path, nil)
	r.RemoteAddr = remoteAddr
	return r
}

// requestFrom returns a request that arrived on a connection from remoteAddr.
func requestFrom(remoteAddr string) *http.Request {
	return requestTo("/", remoteAddr)
}

// requestWithHeader returns a request carrying the named header.
func requestWithHeader(name, value string) *http.Request {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set(name, value)
	return r
}

func TestRemoteAddr(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		remoteAddr string
		want       netip.Addr
		wantErr    error
	}{
		{
			name:       "AddressWithPort",
			remoteAddr: "192.0.2.10:1234",
			want:       netip.MustParseAddr("192.0.2.10"),
			wantErr:    nil,
		}, {
			name:       "AddressWithoutPort",
			remoteAddr: "192.0.2.10",
			want:       netip.MustParseAddr("192.0.2.10"),
			wantErr:    nil,
		}, {
			name:       "IPv6AddressWithPort",
			remoteAddr: "[2001:db8::1]:1234",
			want:       netip.MustParseAddr("2001:db8::1"),
			wantErr:    nil,
		}, {
			name:       "IPv4MappedIPv6Address",
			remoteAddr: "[::ffff:192.0.2.10]:1234",
			want:       netip.MustParseAddr("192.0.2.10"),
			wantErr:    nil,
		}, {
			name:       "AddressWithZone",
			remoteAddr: "[fe80::1%eth0]:1234",
			want:       netip.MustParseAddr("fe80::1"),
			wantErr:    nil,
		}, {
			name:       "NotAnAddress",
			remoteAddr: "bogus",
			want:       netip.Addr{},
			wantErr:    subnet.ErrUnresolved,
		}, {
			name:       "NoAddress",
			remoteAddr: "",
			want:       netip.Addr{},
			wantErr:    subnet.ErrUnresolved,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := subnet.RemoteAddr()
			r := requestFrom(tc.remoteAddr)

			// Act
			addr, err := sut.ResolveAddr(r)

			// Assert
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("RemoteAddr().ResolveAddr(...) = %v, want %v", got, want)
			}
			if got, want := addr, tc.want; !cmp.Equal(got, want, cmpopts.EquateComparable(netip.Addr{})) {
				t.Errorf("RemoteAddr().ResolveAddr(...) = %v, want %v", got, want)
			}
		})
	}
}

func TestForwarded(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		value   string
		trusted []netip.Prefix
		want    netip.Addr
		wantErr error
	}{
		{
			name:    "SingleAddress",
			value:   "192.0.2.10",
			trusted: nil,
			want:    netip.MustParseAddr("192.0.2.10"),
			wantErr: nil,
		}, {
			name:    "LastEdgeBoundary",
			value:   "203.0.113.5, 192.0.2.10",
			trusted: nil,
			want:    netip.MustParseAddr("192.0.2.10"),
			wantErr: nil,
		}, {
			name:    "FirstEdgeBoundary",
			value:   "203.0.113.5, 192.0.2.10, 10.0.0.1",
			trusted: subnet.MustParsePrefixes("10.0.0.0/8", "192.0.2.0/24"),
			want:    netip.MustParseAddr("203.0.113.5"),
			wantErr: nil,
		}, {
			name:    "EntryPreceedingClientNotRead",
			value:   "bogus, 203.0.113.5",
			trusted: nil,
			want:    netip.MustParseAddr("203.0.113.5"),
			wantErr: nil,
		}, {
			name:    "WhitespaceEntries",
			value:   "  203.0.113.5 ,  10.0.0.1  ",
			trusted: subnet.MustParsePrefixes("10.0.0.0/8"),
			want:    netip.MustParseAddr("203.0.113.5"),
			wantErr: nil,
		}, {
			name:    "IPv4MappedIPv6Entry",
			value:   "::ffff:192.0.2.10",
			trusted: nil,
			want:    netip.MustParseAddr("192.0.2.10"),
			wantErr: nil,
		}, {
			name:    "HeaderAbsent",
			value:   "",
			trusted: nil,
			want:    netip.Addr{},
			wantErr: subnet.ErrUnresolved,
		}, {
			name:    "EntryNotAddress",
			value:   "bogus",
			trusted: nil,
			want:    netip.Addr{},
			wantErr: subnet.ErrUnresolved,
		}, {
			name:    "EveryAddressTrusted",
			value:   "10.0.0.1, 10.0.0.2",
			trusted: subnet.MustParsePrefixes("10.0.0.0/8"),
			want:    netip.Addr{},
			wantErr: subnet.ErrUnresolved,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := subnet.Forwarded("X-Forwarded-For", tc.trusted...)
			r := requestWithHeader("X-Forwarded-For", tc.value)

			// Act
			addr, err := sut.ResolveAddr(r)

			// Assert
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("Forwarded(...).ResolveAddr(...) = %v, want %v", got, want)
			}
			if got, want := addr, tc.want; !cmp.Equal(got, want, cmpopts.EquateComparable(netip.Addr{})) {
				t.Errorf("Forwarded(...).ResolveAddr(...) = %v, want %v", got, want)
			}
		})
	}
}

func TestFirstAddr(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		resolvers []subnet.Resolver
		want      netip.Addr
		wantErr   error
	}{
		{
			name: "FirstResolverSucceeds",
			resolvers: []subnet.Resolver{
				subnettest.Resolver(netip.MustParseAddr("192.0.2.10")),
				subnettest.Resolver(netip.MustParseAddr("203.0.113.5")),
			},
			want:    netip.MustParseAddr("192.0.2.10"),
			wantErr: nil,
		}, {
			name: "SecondResolverSucceeds",
			resolvers: []subnet.Resolver{
				subnettest.ErrResolver(errTest),
				subnettest.Resolver(netip.MustParseAddr("203.0.113.5")),
			},
			want:    netip.MustParseAddr("203.0.113.5"),
			wantErr: nil,
		}, {
			name: "EveryResolverFails",
			resolvers: []subnet.Resolver{
				subnettest.ErrResolver(errTest),
				subnettest.ErrResolver(errTest),
			},
			want:    netip.Addr{},
			wantErr: errTest,
		}, {
			name:      "NoResolvers",
			resolvers: nil,
			want:      netip.Addr{},
			wantErr:   subnet.ErrUnresolved,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := subnet.FirstAddr(tc.resolvers...)
			r := requestFrom("192.0.2.10:1234")

			// Act
			addr, err := sut.ResolveAddr(r)

			// Assert
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("FirstAddr(...).ResolveAddr(...) = %v, want %v", got, want)
			}
			if got, want := addr, tc.want; !cmp.Equal(got, want, cmpopts.EquateComparable(netip.Addr{})) {
				t.Errorf("FirstAddr(...).ResolveAddr(...) = %v, want %v", got, want)
			}
		})
	}
}

func TestResolverFunc_ResolveAddr_CallsFunc(t *testing.T) {
	t.Parallel()

	// Arrange
	wantAddr := netip.MustParseAddr("192.0.2.10")
	sut := subnet.ResolverFunc(func(*http.Request) (netip.Addr, error) {
		return wantAddr, nil
	})
	r := requestFrom("203.0.113.5:1234")

	// Act
	addr, err := sut.ResolveAddr(r)

	// Assert
	if got, want := err, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("ResolverFunc.ResolveAddr(...) = %v, want %v", got, want)
	}
	if got, want := addr, wantAddr; !cmp.Equal(got, want, cmpopts.EquateComparable(netip.Addr{})) {
		t.Errorf("ResolverFunc.ResolveAddr(...) = %v, want %v", got, want)
	}
}
