package requestkey_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"

	"github.com/bitwizeshift/go-http-middleware/httpserver/requestkey"
	"github.com/bitwizeshift/go-http-middleware/httpserver/requestkey/requestkeytest"
	"github.com/bitwizeshift/go-http-middleware/httpserver/subnet"
	"github.com/bitwizeshift/go-http-middleware/httpserver/subnet/subnettest"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

func TestFunc_Key_CallsFunc(t *testing.T) {
	t.Parallel()

	// Arrange
	sut := requestkey.Func(func(*http.Request) (string, error) {
		return "key", nil
	})
	r := httptest.NewRequest(http.MethodGet, "/", nil)

	// Act
	key, err := sut.Key(r)

	// Assert
	if got, want := err, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("KeyerFunc.Key(...) = %v, want %v", got, want)
	}
	if got, want := key, "key"; !cmp.Equal(got, want) {
		t.Errorf("KeyerFunc.Key(...) = %q, want %q", got, want)
	}
}

func TestSource(t *testing.T) {
	t.Parallel()

	testErr := errors.New("test error")
	testCases := []struct {
		name     string
		resolver subnet.Resolver
		want     string
		wantErr  error
	}{
		{
			name:     "IPv4",
			resolver: subnettest.Resolver(netip.MustParseAddr("192.0.2.1")),
			want:     "addr:192.0.2.1",
			wantErr:  nil,
		},
		{
			name:     "IPv6",
			resolver: subnettest.Resolver(netip.MustParseAddr("2001:db8::1")),
			want:     "addr:2001:db8::1",
			wantErr:  nil,
		},
		{
			name:     "Unresolved",
			resolver: subnettest.ErrResolver(testErr),
			want:     "",
			wantErr:  testErr,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := requestkey.Source(tc.resolver)
			r := httptest.NewRequest(http.MethodGet, "/", nil)

			// Act
			key, err := sut.Key(r)

			// Assert
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("Source(...).Key(...) = %v, want %v", got, want)
			}
			if got, want := key, tc.want; !cmp.Equal(got, want) {
				t.Errorf("Source(...).Key(...) = %q, want %q", got, want)
			}
		})
	}
}

func TestURL(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		method  string
		target  string
		want    string
		wantErr error
	}{
		{
			name:    "PathAndQuery",
			method:  http.MethodGet,
			target:  "/a?b=1",
			want:    "GET /a?b=1",
			wantErr: nil,
		},
		{
			name:    "Root",
			method:  http.MethodHead,
			target:  "/",
			want:    "HEAD /",
			wantErr: nil,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := requestkey.URL()
			r := httptest.NewRequest(tc.method, tc.target, nil)

			// Act
			key, err := sut.Key(r)

			// Assert
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("URL().Key(...) = %v, want %v", got, want)
			}
			if got, want := key, tc.want; !cmp.Equal(got, want) {
				t.Errorf("URL().Key(...) = %q, want %q", got, want)
			}
		})
	}
}

func TestPrefixer(t *testing.T) {
	t.Parallel()

	testErr := errors.New("test error")
	testCases := []struct {
		name    string
		prefix  string
		keyer   requestkey.Keyer
		want    string
		wantErr error
	}{
		{
			name:    "Keyed",
			prefix:  "route",
			keyer:   requestkeytest.FixedKeyer("subject:alice"),
			want:    "route:subject:alice",
			wantErr: nil,
		},
		{
			name:    "Unkeyed",
			prefix:  "route",
			keyer:   requestkeytest.ErrKeyer(testErr),
			want:    "",
			wantErr: testErr,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := requestkey.Prefixer(tc.prefix, tc.keyer)
			r := httptest.NewRequest(http.MethodGet, "/", nil)

			// Act
			key, err := sut.Key(r)

			// Assert
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("Prefixer(...).Key(...) = %v, want %v", got, want)
			}
			if got, want := key, tc.want; !cmp.Equal(got, want) {
				t.Errorf("Prefixer(...).Key(...) = %q, want %q", got, want)
			}
		})
	}
}

func TestConcat(t *testing.T) {
	t.Parallel()

	testErr := errors.New("test error")
	testCases := []struct {
		name    string
		keyers  []requestkey.Keyer
		want    string
		wantErr error
	}{
		{
			name:    "NoKeyers",
			keyers:  nil,
			want:    "",
			wantErr: nil,
		},
		{
			name: "OneKeyer",
			keyers: []requestkey.Keyer{
				requestkeytest.FixedKeyer("subject:alice"),
			},
			want:    "subject:alice",
			wantErr: nil,
		},
		{
			name: "ManyKeyers",
			keyers: []requestkey.Keyer{
				requestkeytest.FixedKeyer("subject:alice"),
				requestkeytest.FixedKeyer("GET /"),
			},
			want:    "subject:alice|GET /",
			wantErr: nil,
		},
		{
			name: "FirstKeyerFails",
			keyers: []requestkey.Keyer{
				requestkeytest.ErrKeyer(testErr),
				requestkeytest.FixedKeyer("subject:alice"),
			},
			want:    "",
			wantErr: testErr,
		},
		{
			name: "LastKeyerFails",
			keyers: []requestkey.Keyer{
				requestkeytest.FixedKeyer("subject:alice"),
				requestkeytest.ErrKeyer(testErr),
			},
			want:    "",
			wantErr: testErr,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := requestkey.Concat(tc.keyers...)
			r := httptest.NewRequest(http.MethodGet, "/", nil)

			// Act
			key, err := sut.Key(r)

			// Assert
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("Concat(...).Key(...) = %v, want %v", got, want)
			}
			if got, want := key, tc.want; !cmp.Equal(got, want) {
				t.Errorf("Concat(...).Key(...) = %q, want %q", got, want)
			}
		})
	}
}
