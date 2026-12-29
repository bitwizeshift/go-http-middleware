package encoding_test

import (
	"compress/zlib"
	"io"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/bitwizeshift/go-http-middleware/httpserver/encoding"
	"github.com/bitwizeshift/go-http-middleware/httpserver/encoding/encodingtest"
)

func TestDeflate(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		level    int
		body     string
		wantName string
		want     string
	}{
		{
			name:     "BestSpeed",
			level:    zlib.BestSpeed,
			body:     "hello, world",
			wantName: "deflate",
			want:     "hello, world",
		},
		{
			name:     "BestCompression",
			level:    zlib.BestCompression,
			body:     strings.Repeat("hello, world", 100),
			wantName: "deflate",
			want:     strings.Repeat("hello, world", 100),
		},
		{
			name:     "NoCompression",
			level:    zlib.NoCompression,
			body:     "hello, world",
			wantName: "deflate",
			want:     "hello, world",
		},
		{
			name:     "Empty",
			level:    zlib.BestSpeed,
			body:     "",
			wantName: "deflate",
			want:     "",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := encoding.Deflate(tc.level)

			// Act
			encoded := encodingtest.Encode(t, sut.Encoder, tc.body)
			decodedByStdlib := inflate(t, encoded)
			decoded := encodingtest.Decode(t, sut.Decoder, encoded)

			// Assert
			if got, want := sut.Name, tc.wantName; !cmp.Equal(got, want) {
				t.Errorf("Deflate(...).Name = %v, want %v", got, want)
			}
			if got, want := decodedByStdlib, tc.want; !cmp.Equal(got, want) {
				t.Errorf("zlib.NewReader(Deflate(...).Encoder) = %v, want %v", got, want)
			}
			if got, want := decoded, tc.want; !cmp.Equal(got, want) {
				t.Errorf("Deflate(...).Decoder = %v, want %v", got, want)
			}
		})
	}
}

// inflate decodes body with [compress/zlib], and fails the test on an error.
func inflate(t *testing.T, body string) string {
	t.Helper()

	r, err := zlib.NewReader(strings.NewReader(body))
	if err != nil {
		t.Fatalf("zlib.NewReader: %v", err)
	}
	decoded, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("zlib.NewReader.Read: %v", err)
	}
	return string(decoded)
}
