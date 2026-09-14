package encodingtest_test

import (
	"bytes"
	"compress/gzip"
	"io"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/bitwizeshift/go-http-middleware/httpserver/encoding"
	"github.com/bitwizeshift/go-http-middleware/httpserver/encoding/encodingtest"
)

func TestEncode(t *testing.T) {
	t.Parallel()

	// Arrange
	coding := encoding.Gzip(gzip.BestSpeed)
	want := gzipString(t, "hello, world")

	// Act
	encoded := encodingtest.Encode(t, coding.Encoder, "hello, world")

	// Assert
	if got, want := encoded, want; !cmp.Equal(got, want) {
		t.Errorf("Encode(...) = %q, want %q", got, want)
	}
}

func TestDecode(t *testing.T) {
	t.Parallel()

	// Arrange
	coding := encoding.Gzip(gzip.BestSpeed)
	encoded := gzipString(t, "hello, world")

	// Act
	decoded := encodingtest.Decode(t, coding.Decoder, encoded)

	// Assert
	if got, want := decoded, "hello, world"; !cmp.Equal(got, want) {
		t.Errorf("Decode(...) = %q, want %q", got, want)
	}
}

// gzipString returns s encoded with [compress/gzip] at [gzip.BestSpeed].
func gzipString(t *testing.T, s string) string {
	t.Helper()

	var buf bytes.Buffer
	w, err := gzip.NewWriterLevel(&buf, gzip.BestSpeed)
	if err != nil {
		t.Fatalf("gzip.NewWriterLevel: %v", err)
	}
	if _, err := io.Copy(w, strings.NewReader(s)); err != nil {
		t.Fatalf("gzip.Writer.Write: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("gzip.Writer.Close: %v", err)
	}
	return buf.String()
}
