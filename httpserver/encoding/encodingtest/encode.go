// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package encodingtest

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/bitwizeshift/go-http-middleware/httpserver/encoding"
)

// Encode returns body encoded with encoder. It fails the test when the
// encoder returns an error.
func Encode(t testing.TB, encoder encoding.ResponseEncoder, body string) string {
	t.Helper()

	var buf bytes.Buffer
	w, err := encoder.EncodeResponse(&buf)
	if err != nil {
		t.Fatalf("compresstest.Encode: NewWriter: %v", err)
	}
	if _, err := io.WriteString(w, body); err != nil {
		t.Fatalf("compresstest.Encode: Write: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("compresstest.Encode: Close: %v", err)
	}
	return buf.String()
}

// Decode returns body decoded with decoder. It fails the test when the
// decoder returns an error.
func Decode(t testing.TB, decoder encoding.RequestDecoder, body string) string {
	t.Helper()

	r, err := decoder.DecodeRequest(strings.NewReader(body))
	if err != nil {
		t.Fatalf("compresstest.Decode: NewReader: %v", err)
	}
	decoded, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("compresstest.Decode: Read: %v", err)
	}
	if err := r.Close(); err != nil {
		t.Fatalf("compresstest.Decode: Close: %v", err)
	}
	return string(decoded)
}
