package subnet_test

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/bitwizeshift/go-http-middleware/httpserver"
	"github.com/bitwizeshift/go-http-middleware/httpserver/subnet"
	"github.com/bitwizeshift/go-http-middleware/httpserver/subnet/subnettest"
)

func nextHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("next"))
	})
}

func statusBody(status int) string {
	return http.StatusText(status) + "\n"
}

func TestAllow(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		resolver   subnet.Resolver
		prefixes   []netip.Prefix
		wantStatus int
		wantBody   string
	}{
		{
			name:       "AddressWithPrefix",
			resolver:   subnettest.Resolver(netip.MustParseAddr("192.0.2.10")),
			prefixes:   subnet.MustParsePrefixes("192.0.2.0/24"),
			wantStatus: http.StatusOK,
			wantBody:   "next",
		}, {
			name:       "AddressWithinPrefix",
			resolver:   subnettest.Resolver(netip.MustParseAddr("10.1.2.3")),
			prefixes:   subnet.MustParsePrefixes("192.0.2.0/24", "10.0.0.0/8"),
			wantStatus: http.StatusOK,
			wantBody:   "next",
		}, {
			name:       "AddressOutsidePrefix",
			resolver:   subnettest.Resolver(netip.MustParseAddr("198.51.100.1")),
			prefixes:   subnet.MustParsePrefixes("192.0.2.0/24"),
			wantStatus: http.StatusForbidden,
			wantBody:   statusBody(http.StatusForbidden),
		}, {
			name:       "AddressDifferentFamilies",
			resolver:   subnettest.Resolver(netip.MustParseAddr("2001:db8::1")),
			prefixes:   subnet.MustParsePrefixes("192.0.2.0/24"),
			wantStatus: http.StatusForbidden,
			wantBody:   statusBody(http.StatusForbidden),
		}, {
			name:       "NoPrefixes",
			resolver:   subnettest.Resolver(netip.MustParseAddr("192.0.2.10")),
			prefixes:   nil,
			wantStatus: http.StatusForbidden,
			wantBody:   statusBody(http.StatusForbidden),
		}, {
			name:       "AddressNotResolved",
			resolver:   subnettest.ErrResolver(errTest),
			prefixes:   subnet.MustParsePrefixes("192.0.2.0/24"),
			wantStatus: http.StatusForbidden,
			wantBody:   statusBody(http.StatusForbidden),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := subnet.Allow(tc.resolver, tc.prefixes...).Chain(nextHandler())
			r := requestFrom("192.0.2.10:1234")
			w := httptest.NewRecorder()

			// Act
			sut.ServeHTTP(w, r)

			// Assert
			if got, want := w.Code, tc.wantStatus; !cmp.Equal(got, want) {
				t.Fatalf("ServeHTTP(...) = %d, want %d", got, want)
			}
			if got, want := w.Body.String(), tc.wantBody; !cmp.Equal(got, want) {
				t.Errorf("ServeHTTP(...) = %q, want %q", got, want)
			}
		})
	}
}

func TestDeny(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		resolver   subnet.Resolver
		prefixes   []netip.Prefix
		wantStatus int
		wantBody   string
	}{
		{
			name:       "AddressWithinPrefix",
			resolver:   subnettest.Resolver(netip.MustParseAddr("192.0.2.10")),
			prefixes:   subnet.MustParsePrefixes("192.0.2.0/24"),
			wantStatus: http.StatusForbidden,
			wantBody:   statusBody(http.StatusForbidden),
		}, {
			name:       "AddressMatchesLaterPrefix",
			resolver:   subnettest.Resolver(netip.MustParseAddr("10.1.2.3")),
			prefixes:   subnet.MustParsePrefixes("192.0.2.0/24", "10.0.0.0/8"),
			wantStatus: http.StatusForbidden,
			wantBody:   statusBody(http.StatusForbidden),
		}, {
			name:       "AddressNotInprefix",
			resolver:   subnettest.Resolver(netip.MustParseAddr("198.51.100.1")),
			prefixes:   subnet.MustParsePrefixes("192.0.2.0/24"),
			wantStatus: http.StatusOK,
			wantBody:   "next",
		}, {
			name:       "NoPrefix",
			resolver:   subnettest.Resolver(netip.MustParseAddr("192.0.2.10")),
			prefixes:   nil,
			wantStatus: http.StatusOK,
			wantBody:   "next",
		}, {
			name:       "Unresolved",
			resolver:   subnettest.ErrResolver(errTest),
			prefixes:   subnet.MustParsePrefixes("192.0.2.0/24"),
			wantStatus: http.StatusForbidden,
			wantBody:   statusBody(http.StatusForbidden),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := subnet.Deny(tc.resolver, tc.prefixes...).Chain(nextHandler())
			r := requestFrom("192.0.2.10:1234")
			w := httptest.NewRecorder()

			// Act
			sut.ServeHTTP(w, r)

			// Assert
			if got, want := w.Code, tc.wantStatus; !cmp.Equal(got, want) {
				t.Fatalf("ServeHTTP(...) = %d, want %d", got, want)
			}
			if got, want := w.Body.String(), tc.wantBody; !cmp.Equal(got, want) {
				t.Errorf("ServeHTTP(...) = %q, want %q", got, want)
			}
		})
	}
}

func TestAllow_AddressAdmitted_StoresAddr(t *testing.T) {
	t.Parallel()

	// Arrange
	wantAddr := netip.MustParseAddr("192.0.2.10")
	var stored netip.Addr
	next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		stored, _ = subnet.AddrFrom(r.Context())
	})
	sut := subnet.Allow(subnettest.Resolver(wantAddr), subnet.MustParsePrefixes("192.0.2.0/24")...).Chain(next)
	r := requestFrom("192.0.2.10:1234")
	w := httptest.NewRecorder()

	// Act
	sut.ServeHTTP(w, r)

	// Assert
	if got, want := stored, wantAddr; !cmp.Equal(got, want, cmpopts.EquateComparable(netip.Addr{})) {
		t.Errorf("AddrFrom(...) = %v, want %v", got, want)
	}
}

func TestDeny_AddressAdmitted_StoresAddr(t *testing.T) {
	t.Parallel()

	// Arrange
	wantAddr := netip.MustParseAddr("198.51.100.1")
	var stored netip.Addr
	next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		stored, _ = subnet.AddrFrom(r.Context())
	})
	sut := subnet.Deny(subnettest.Resolver(wantAddr), subnet.MustParsePrefixes("192.0.2.0/24")...).Chain(next)
	r := requestFrom("192.0.2.10:1234")
	w := httptest.NewRecorder()

	// Act
	sut.ServeHTTP(w, r)

	// Assert
	if got, want := stored, wantAddr; !cmp.Equal(got, want, cmpopts.EquateComparable(netip.Addr{})) {
		t.Errorf("AddrFrom(...) = %v, want %v", got, want)
	}
}

func TestAllow_RouterSharedMiddleware(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		remoteAddr string
		wantStatus int
		wantBody   string
	}{
		{
			name:       "AddressWithinPrefix",
			remoteAddr: "192.0.2.10:1234",
			wantStatus: http.StatusOK,
			wantBody:   "next",
		}, {
			name:       "AddressOutsidePrefix",
			remoteAddr: "198.51.100.1:1234",
			wantStatus: http.StatusForbidden,
			wantBody:   statusBody(http.StatusForbidden),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			middleware := subnet.Allow(subnet.RemoteAddr(), subnet.MustParsePrefixes("192.0.2.0/24")...)
			sut := httpserver.NewRouter(middleware)
			sut.Handle("/admin", nextHandler())
			r := requestTo("/admin", tc.remoteAddr)
			w := httptest.NewRecorder()

			// Act
			sut.ServeHTTP(w, r)

			// Assert
			if got, want := w.Code, tc.wantStatus; !cmp.Equal(got, want) {
				t.Fatalf("ServeHTTP(...) = %d, want %d", got, want)
			}
			if got, want := w.Body.String(), tc.wantBody; !cmp.Equal(got, want) {
				t.Errorf("ServeHTTP(...) = %q, want %q", got, want)
			}
		})
	}
}
