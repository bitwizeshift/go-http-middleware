package encoding_test

import (
	"compress/gzip"
	"io"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/bitwizeshift/go-http-middleware/httpserver/encoding"
	"github.com/bitwizeshift/go-http-middleware/httpserver/encoding/encodingtest"
)

func TestGzip(t *testing.T) {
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
			level:    gzip.BestSpeed,
			body:     "hello, world",
			wantName: "gzip",
			want:     "hello, world",
		},
		{
			name:     "BestCompression",
			level:    gzip.BestCompression,
			body:     strings.Repeat("hello, world", 100),
			wantName: "gzip",
			want:     strings.Repeat("hello, world", 100),
		},
		{
			name:     "NoCompression",
			level:    gzip.NoCompression,
			body:     "hello, world",
			wantName: "gzip",
			want:     "hello, world",
		},
		{
			name:     "Empty",
			level:    gzip.BestSpeed,
			body:     "",
			wantName: "gzip",
			want:     "",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := encoding.Gzip(tc.level)

			// Act
			encoded := encodingtest.Encode(t, sut.Encoder, tc.body)
			decodedByStdlib := gunzip(t, encoded)
			decoded := encodingtest.Decode(t, sut.Decoder, encoded)

			// Assert
			if got, want := sut.Name, tc.wantName; !cmp.Equal(got, want) {
				t.Errorf("Gzip(...).Name = %v, want %v", got, want)
			}
			if got, want := decodedByStdlib, tc.want; !cmp.Equal(got, want) {
				t.Errorf("gzip.NewReader(Gzip(...).Encoder) = %v, want %v", got, want)
			}
			if got, want := decoded, tc.want; !cmp.Equal(got, want) {
				t.Errorf("Gzip(...).Decoder = %v, want %v", got, want)
			}
		})
	}
}

// gunzip decodes body with [compress/gzip], and fails the test on an error.
func gunzip(t *testing.T, body string) string {
	t.Helper()

	r, err := gzip.NewReader(strings.NewReader(body))
	if err != nil {
		t.Fatalf("gzip.NewReader: %v", err)
	}
	decoded, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("gzip.NewReader.Read: %v", err)
	}
	return string(decoded)
}
