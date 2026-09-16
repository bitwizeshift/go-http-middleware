package httpclient_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/bitwizeshift/go-http-middleware/httpclient"
	"github.com/bitwizeshift/go-http-middleware/httpclient/httpclienttest"
)

const headerOrder = "X-Order"

// compareRoundTrippers returns a [cmp.Option] that compares two
// [http.RoundTripper] values by identity.
func compareRoundTrippers() cmp.Option {
	return cmp.Comparer(func(lhs, rhs http.RoundTripper) bool {
		return lhs == rhs
	})
}

func TestChain(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		middlewares []httpclient.Middleware
		want        []string
	}{
		{
			name:        "NoMiddleware",
			middlewares: nil,
			want:        nil,
		},
		{
			name: "OneMiddleware",
			middlewares: []httpclient.Middleware{
				httpclienttest.AddHeader(headerOrder, "m1"),
			},
			want: []string{"m1"},
		},
		{
			name: "ThreeMiddlewaresInOrder",
			middlewares: []httpclient.Middleware{
				httpclienttest.AddHeader(headerOrder, "m1"),
				httpclienttest.AddHeader(headerOrder, "m2"),
				httpclienttest.AddHeader(headerOrder, "m3"),
			},
			want: []string{"m1", "m2", "m3"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			req := httptest.NewRequest(http.MethodGet, "http://example.com/", nil)
			client := &http.Client{Transport: httpclienttest.EchoRoundTripper()}

			// Act
			sut := httpclient.Chain(client, tc.middlewares...)
			resp, err := sut.Transport.RoundTrip(req)
			order := resp.Request.Header.Values(headerOrder)

			// Assert
			if got, want := err, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("Chain(...).Transport.RoundTrip(...) = %v, want %v", got, want)
			}
			if got, want := order, tc.want; !cmp.Equal(got, want, cmpopts.EquateEmpty()) {
				t.Errorf("Chain(...) order (-want +got):\n%s", cmp.Diff(want, got))
			}
		})
	}
}

func TestChain_WithNilTransport_UsesDefaultTransport(t *testing.T) {
	t.Parallel()

	// Arrange
	client := &http.Client{}
	want := http.DefaultTransport

	// Act
	sut := httpclient.Chain(client)

	// Assert
	if got, want := sut.Transport, want; !cmp.Equal(got, want, compareRoundTrippers()) {
		t.Errorf("Chain(...).Transport = %v, want %v", got, want)
	}
}

func TestGroup(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		middlewares []httpclient.Middleware
		want        []string
	}{
		{
			name:        "Empty",
			middlewares: nil,
			want:        nil,
		},
		{
			name: "PreservesOrder",
			middlewares: []httpclient.Middleware{
				httpclienttest.AddHeader(headerOrder, "m1"),
				httpclienttest.AddHeader(headerOrder, "m2"),
				httpclienttest.AddHeader(headerOrder, "m3"),
			},
			want: []string{"m1", "m2", "m3"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			req := httptest.NewRequest(http.MethodGet, "http://example.com/", nil)
			client := &http.Client{Transport: httpclienttest.EchoRoundTripper()}
			sut := httpclient.Group(tc.middlewares...)

			// Act
			transport := sut.Chain(client.Transport)
			resp, err := transport.RoundTrip(req)
			order := resp.Request.Header.Values(headerOrder)

			// Assert
			if got, want := err, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("Group(...).Chain(...).RoundTrip(...) = %v, want %v", got, want)
			}
			if got, want := order, tc.want; !cmp.Equal(got, want, cmpopts.EquateEmpty()) {
				t.Errorf("Group(...) order (-want +got):\n%s", cmp.Diff(want, got))
			}
		})
	}
}

func TestMiddlewareFunc_Chain(t *testing.T) {
	t.Parallel()

	// Arrange
	req := httptest.NewRequest(http.MethodGet, "http://example.com/", nil)
	want := []string{"m1"}
	sut := httpclient.MiddlewareFunc(func(next http.RoundTripper) http.RoundTripper {
		return httpclienttest.AddHeader(headerOrder, "m1").Chain(next)
	})

	// Act
	transport := sut.Chain(httpclienttest.EchoRoundTripper())
	resp, err := transport.RoundTrip(req)
	order := resp.Request.Header.Values(headerOrder)

	// Assert
	if got, want := err, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("MiddlewareFunc.Chain(...).RoundTrip(...) = %v, want %v", got, want)
	}
	if got, want := order, want; !cmp.Equal(got, want) {
		t.Errorf("MiddlewareFunc.Chain(...) order (-want +got):\n%s", cmp.Diff(want, got))
	}
}
