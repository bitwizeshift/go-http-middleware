package fingerprint_test

import (
	"context"
	"crypto/tls"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/bitwizeshift/go-http-middleware/httpserver/auth"
	"github.com/bitwizeshift/go-http-middleware/httpserver/fingerprint"
	"github.com/bitwizeshift/go-http-middleware/httpserver/subnet"
	"github.com/bitwizeshift/go-http-middleware/httpserver/subnet/subnettest"
)

// separated joins values with the byte that divides the fields of a source.
func separated(values ...string) string {
	return strings.Join(values, "\x00")
}

func TestSourceFunc_Read(t *testing.T) {
	t.Parallel()

	// Arrange
	sut := fingerprint.SourceFunc(func(*http.Request) (string, error) {
		return "value", nil
	})
	r := httptest.NewRequest(http.MethodGet, "/", nil)

	// Act
	got, err := sut.Read(r)

	// Assert
	if got, want := err, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("SourceFunc.Read() error = %v, want %v", got, want)
	}
	if got, want := got, "value"; !cmp.Equal(got, want) {
		t.Errorf("SourceFunc.Read() = %q, want %q", got, want)
	}
}

func TestClientAddr(t *testing.T) {
	t.Parallel()

	testErr := errors.New("test error")
	testCases := []struct {
		name     string
		resolver subnet.Resolver
		want     string
		wantErr  error
	}{
		{
			name:     "Resolved",
			resolver: subnettest.Resolver(netip.MustParseAddr("192.0.2.1")),
			want:     "192.0.2.1",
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
			sut := fingerprint.ClientAddrSource(tc.resolver)
			r := httptest.NewRequest(http.MethodGet, "/", nil)

			// Act
			got, err := sut.Read(r)

			// Assert
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("ClientAddr().Read() error = %v, want %v", got, want)
			}
			if got, want := got, tc.want; !cmp.Equal(got, want) {
				t.Errorf("ClientAddr().Read() = %q, want %q", got, want)
			}
		})
	}
}

func TestHeader(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		names  []string
		header http.Header
		want   string
	}{
		{
			name:   "NoNames",
			names:  nil,
			header: http.Header{"User-Agent": {"curl"}},
			want:   "",
		},
		{
			name:   "Present",
			names:  []string{"User-Agent"},
			header: http.Header{"User-Agent": {"curl"}},
			want:   "curl",
		},
		{
			name:   "Absent",
			names:  []string{"User-Agent"},
			header: http.Header{},
			want:   "",
		},
		{
			name:   "SeveralNames",
			names:  []string{"Accept", "Accept-Language"},
			header: http.Header{"Accept": {"text/html"}, "Accept-Language": {"en"}},
			want:   separated("text/html", "en"),
		},
		{
			name:   "SeveralValues",
			names:  []string{"Accept"},
			header: http.Header{"Accept": {"text/html", "text/plain"}},
			want:   "text/html,text/plain",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := fingerprint.HeaderSource(tc.names...)
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.Header = tc.header

			// Act
			got, err := sut.Read(r)

			// Assert
			if got, want := err, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("Header().Read() error = %v, want %v", got, want)
			}
			if got, want := got, tc.want; !cmp.Equal(got, want) {
				t.Errorf("Header().Read() = %q, want %q", got, want)
			}
		})
	}
}

func TestUserAgent(t *testing.T) {
	t.Parallel()

	// Arrange
	sut := fingerprint.UserAgentSource()
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("User-Agent", "curl")

	// Act
	got, err := sut.Read(r)

	// Assert
	if got, want := err, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("UserAgent().Read() error = %v, want %v", got, want)
	}
	if got, want := got, "curl"; !cmp.Equal(got, want) {
		t.Errorf("UserAgent().Read() = %q, want %q", got, want)
	}
}

func TestAccept(t *testing.T) {
	t.Parallel()

	// Arrange
	sut := fingerprint.AcceptHeaderSource()
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("Accept", "text/html")
	r.Header.Set("Accept-Language", "en")
	r.Header.Set("Accept-Encoding", "gzip")

	// Act
	got, err := sut.Read(r)

	// Assert
	if got, want := err, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("Accept().Read() error = %v, want %v", got, want)
	}
	if got, want := got, separated("text/html", "en", "gzip"); !cmp.Equal(got, want) {
		t.Errorf("Accept().Read() = %q, want %q", got, want)
	}
}

func TestCookie(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		cookies []*http.Cookie
		want    string
	}{
		{
			name:    "Present",
			cookies: []*http.Cookie{{Name: "session", Value: "abc"}},
			want:    "abc",
		},
		{
			name:    "Absent",
			cookies: []*http.Cookie{{Name: "other", Value: "abc"}},
			want:    "",
		},
		{
			name:    "NoCookies",
			cookies: nil,
			want:    "",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := fingerprint.CookieSource("session")
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			for _, cookie := range tc.cookies {
				r.AddCookie(cookie)
			}

			// Act
			got, err := sut.Read(r)

			// Assert
			if got, want := err, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("Cookie().Read() error = %v, want %v", got, want)
			}
			if got, want := got, tc.want; !cmp.Equal(got, want) {
				t.Errorf("Cookie().Read() = %q, want %q", got, want)
			}
		})
	}
}

// tlsState returns the connection state of a TLS 1.3 connection that
// negotiated HTTP/2.
func tlsState() *tls.ConnectionState {
	return &tls.ConnectionState{
		Version:            tls.VersionTLS13,
		CipherSuite:        tls.TLS_AES_128_GCM_SHA256,
		NegotiatedProtocol: "h2",
	}
}

func TestTLS(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		state *tls.ConnectionState
		want  string
	}{
		{
			name:  "Secure",
			state: tlsState(),
			want:  separated("TLS 1.3", "TLS_AES_128_GCM_SHA256", "h2"),
		},
		{
			name:  "Plain",
			state: nil,
			want:  "",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := fingerprint.TLSSource()
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.TLS = tc.state

			// Act
			got, err := sut.Read(r)

			// Assert
			if got, want := err, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("TLS().Read() error = %v, want %v", got, want)
			}
			if got, want := got, tc.want; !cmp.Equal(got, want) {
				t.Errorf("TLS().Read() = %q, want %q", got, want)
			}
		})
	}
}

func TestSubject(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		ctx  context.Context
		want string
	}{
		{
			name: "Authenticated",
			ctx:  auth.WithSubject(context.Background(), auth.Subject{ID: "alice"}),
			want: "alice",
		},
		{
			name: "Anonymous",
			ctx:  context.Background(),
			want: "",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := fingerprint.SubjectSource()
			r := httptest.NewRequestWithContext(tc.ctx, http.MethodGet, "/", nil)

			// Act
			got, err := sut.Read(r)

			// Assert
			if got, want := err, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("Subject().Read() error = %v, want %v", got, want)
			}
			if got, want := got, tc.want; !cmp.Equal(got, want) {
				t.Errorf("Subject().Read() = %q, want %q", got, want)
			}
		})
	}
}
