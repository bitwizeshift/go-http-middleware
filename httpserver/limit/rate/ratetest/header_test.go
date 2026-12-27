package ratetest_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/bitwizeshift/go-http-middleware/httpserver/limit/rate"
	"github.com/bitwizeshift/go-http-middleware/httpserver/limit/rate/ratetest"
)

func TestNoOpHeaderWriter_WriteHeader_WritesNothing(t *testing.T) {
	t.Parallel()

	// Arrange
	sut := ratetest.NoOpHeaderWriter()
	header := http.Header{}

	// Act
	sut.Write(header, rate.Decision{Limit: 10}, time.Unix(100, 0))

	// Assert
	if got, want := header, (http.Header{}); !cmp.Equal(got, want) {
		t.Errorf("NoOpHeaderWriter().WriteHeader(...) = diff (-want +got):\n%s", cmp.Diff(want, got))
	}
}

func TestFixedHeaderWriter_WriteHeader_CopiesFields(t *testing.T) {
	t.Parallel()

	// Arrange
	fields := http.Header{"X-Test": []string{"present"}}
	sut := ratetest.FixedHeaderWriter(fields)
	header := http.Header{"X-Other": []string{"kept"}}

	// Act
	sut.Write(header, rate.Decision{Limit: 10}, time.Unix(100, 0))

	// Assert
	wantHeader := http.Header{
		"X-Other": []string{"kept"},
		"X-Test":  []string{"present"},
	}
	if got, want := header, wantHeader; !cmp.Equal(got, want) {
		t.Errorf("FixedHeaderWriter(...).WriteHeader(...) = diff (-want +got):\n%s", cmp.Diff(want, got))
	}
}
