package header_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/bitwizeshift/go-http-middleware/httpserver/header"
)

func TestSecurity(t *testing.T) {
	t.Parallel()

	// Arrange
	want := http.Header{
		"X-Content-Type-Options": {"nosniff"},
		"X-Frame-Options":        {"DENY"},
		"Referrer-Policy":        {"no-referrer"},
	}

	// Act
	headers := header.Security()

	// Assert
	if got, want := headers, want; !cmp.Equal(got, want) {
		t.Errorf("Security() = %v, want %v", got, want)
	}
}

func TestHSTS(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		age        time.Duration
		subdomains bool
		want       http.Header
	}{
		{
			name:       "HostAlone",
			age:        365 * 24 * time.Hour,
			subdomains: false,
			want: http.Header{
				"Strict-Transport-Security": {"max-age=31536000"},
			},
		}, {
			name:       "HostAndSubdomains",
			age:        365 * 24 * time.Hour,
			subdomains: true,
			want: http.Header{
				"Strict-Transport-Security": {"max-age=31536000; includeSubDomains"},
			},
		}, {
			name:       "TruncatedToWholeSeconds",
			age:        90500 * time.Millisecond,
			subdomains: false,
			want: http.Header{
				"Strict-Transport-Security": {"max-age=90"},
			},
		}, {
			name:       "Negative",
			age:        -time.Hour,
			subdomains: false,
			want: http.Header{
				"Strict-Transport-Security": {"max-age=0"},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			age, subdomains := tc.age, tc.subdomains

			// Act
			headers := header.HSTS(age, subdomains)

			// Assert
			if got, want := headers, tc.want; !cmp.Equal(got, want) {
				t.Errorf("HSTS(%v, %t) = %v, want %v", age, subdomains, got, want)
			}
		})
	}
}
