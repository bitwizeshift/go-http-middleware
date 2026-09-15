package header_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/bitwizeshift/go-http-middleware/httpserver/header"
)

func TestNoCache(t *testing.T) {
	t.Parallel()

	// Arrange
	want := http.Header{
		"Cache-Control": {"no-store, no-cache, must-revalidate, max-age=0"},
		"Pragma":        {"no-cache"},
		"Expires":       {"0"},
	}

	// Act
	headers := header.NoCache()

	// Assert
	if got, want := headers, want; !cmp.Equal(got, want) {
		t.Errorf("NoCache() = %v, want %v", got, want)
	}
}

func TestCacheFor(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		age  time.Duration
		want http.Header
	}{
		{
			name: "OneHour",
			age:  time.Hour,
			want: http.Header{"Cache-Control": {"public, max-age=3600"}},
		}, {
			name: "TruncatedToWholeSeconds",
			age:  90500 * time.Millisecond,
			want: http.Header{"Cache-Control": {"public, max-age=90"}},
		}, {
			name: "BelowOneSecond",
			age:  500 * time.Millisecond,
			want: http.Header{"Cache-Control": {"public, max-age=0"}},
		}, {
			name: "Negative",
			age:  -time.Hour,
			want: http.Header{"Cache-Control": {"public, max-age=0"}},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			age := tc.age

			// Act
			headers := header.CacheFor(age)

			// Assert
			if got, want := headers, tc.want; !cmp.Equal(got, want) {
				t.Errorf("CacheFor(%v) = %v, want %v", age, got, want)
			}
		})
	}
}
