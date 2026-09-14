package encodingtest_test

import (
	"compress/flate"
	"compress/gzip"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/bitwizeshift/go-http-middleware/httpserver/encoding"
	"github.com/bitwizeshift/go-http-middleware/httpserver/encoding/encodingtest"
)

func TestCompareCodings(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		lhs  encoding.Encoding
		rhs  encoding.Encoding
		want bool
	}{
		{
			name: "SameName",
			lhs:  encoding.Gzip(gzip.BestSpeed),
			rhs:  encoding.Gzip(gzip.BestCompression),
			want: true,
		},
		{
			name: "DifferentName",
			lhs:  encoding.Gzip(gzip.BestSpeed),
			rhs:  encoding.Deflate(flate.BestSpeed),
			want: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := encodingtest.CompareCodings()

			// Act
			equal := cmp.Equal(tc.lhs, tc.rhs, sut)

			// Assert
			if got, want := equal, tc.want; !cmp.Equal(got, want) {
				t.Errorf("cmp.Equal(..., CompareCodings()) = %v, want %v", got, want)
			}
		})
	}
}
