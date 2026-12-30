package subnettest_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/bitwizeshift/go-http-middleware/httpserver/subnet"
	"github.com/bitwizeshift/go-http-middleware/httpserver/subnet/subnettest"
)

var errTest = errors.New("test error")

func TestResolver_AnyRequest_ReturnsAddr(t *testing.T) {
	t.Parallel()

	// Arrange
	wantAddr := netip.MustParseAddr("192.0.2.10")
	sut := subnettest.Resolver(wantAddr)
	r := httptest.NewRequest(http.MethodGet, "/", nil)

	// Act
	addr, err := sut.ResolveAddr(r)

	// Assert
	if got, want := err, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("Resolver(...).ResolveAddr(...) = %v, want %v", got, want)
	}
	if got, want := addr, wantAddr; !cmp.Equal(got, want, cmpopts.EquateComparable(netip.Addr{})) {
		t.Errorf("Resolver(...).ResolveAddr(...) = %v, want %v", got, want)
	}
}

func TestErrResolver(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		err     error
		wantErr error
	}{
		{
			name:    "MatchesError",
			err:     errTest,
			wantErr: errTest,
		}, {
			name:    "MatchesSentinel",
			err:     errTest,
			wantErr: subnet.ErrUnresolved,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := subnettest.ErrResolver(tc.err)
			r := httptest.NewRequest(http.MethodGet, "/", nil)

			// Act
			addr, err := sut.ResolveAddr(r)

			// Assert
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("ErrResolver(...).ResolveAddr(...) = %v, want %v", got, want)
			}
			if got, want := addr, (netip.Addr{}); !cmp.Equal(got, want, cmpopts.EquateComparable(netip.Addr{})) {
				t.Errorf("ErrResolver(...).ResolveAddr(...) = %v, want %v", got, want)
			}
		})
	}
}
