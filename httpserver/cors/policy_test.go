package cors_test

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/bitwizeshift/go-http-middleware/httpserver/cors"
)

func TestOrigins(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		origins []string
		origin  string
		want    bool
	}{
		{
			name:    "OriginInTheList",
			origins: []string{"https://example.com"},
			origin:  "https://example.com",
			want:    true,
		}, {
			name:    "OriginLaterInTheList",
			origins: []string{"https://example.com", "https://other.test"},
			origin:  "https://other.test",
			want:    true,
		}, {
			name:    "OriginOutsideTheList",
			origins: []string{"https://example.com"},
			origin:  "https://evil.test",
			want:    false,
		}, {
			name:    "SchemeDiffers",
			origins: []string{"https://example.com"},
			origin:  "http://example.com",
			want:    false,
		}, {
			name:    "CaseDiffers",
			origins: []string{"https://example.com"},
			origin:  "https://EXAMPLE.com",
			want:    false,
		}, {
			name:    "EmptyList",
			origins: nil,
			origin:  "https://example.com",
			want:    false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := cors.Origins(tc.origins...)
			origin := tc.origin

			// Act
			matched := sut.MatchOrigin(origin)

			// Assert
			if got, want := matched, tc.want; !cmp.Equal(got, want) {
				t.Errorf("MatchOrigin(%q) = %t, want %t", origin, got, want)
			}
		})
	}
}

func TestAnyOrigin(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		origin string
		want   bool
	}{
		{
			name:   "NamedOrigin",
			origin: "https://example.com",
			want:   true,
		}, {
			name:   "AnotherOrigin",
			origin: "https://other.test",
			want:   true,
		}, {
			name:   "NullOrigin",
			origin: "null",
			want:   true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := cors.AnyOrigin()
			origin := tc.origin

			// Act
			matched := sut.MatchOrigin(origin)

			// Assert
			if got, want := matched, tc.want; !cmp.Equal(got, want) {
				t.Errorf("MatchOrigin(%q) = %t, want %t", origin, got, want)
			}
		})
	}
}

func TestOriginMatcherFunc(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		origin string
		want   bool
	}{
		{
			name:   "SubdomainOfTheHost",
			origin: "https://app.example.com",
			want:   true,
		}, {
			name:   "AnotherHost",
			origin: "https://evil.test",
			want:   false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := cors.OriginMatcherFunc(func(origin string) bool {
				return strings.HasSuffix(origin, ".example.com")
			})
			origin := tc.origin

			// Act
			matched := sut.MatchOrigin(origin)

			// Assert
			if got, want := matched, tc.want; !cmp.Equal(got, want) {
				t.Errorf("MatchOrigin(%q) = %t, want %t", origin, got, want)
			}
		})
	}
}
