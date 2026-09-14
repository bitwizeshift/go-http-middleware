package encodingtest_test

import (
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/bitwizeshift/go-http-middleware/httpserver/encoding/encodingtest"
)

func TestErrEncoder(t *testing.T) {
	t.Parallel()

	// Arrange
	testErr := errors.New("test error")
	sut := encodingtest.ErrEncoder(testErr)

	// Act
	w, err := sut.EncodeResponse(io.Discard)

	// Assert
	if got, want := err, testErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("ErrEncoder(...).NewWriter() error = %v, want %v", got, want)
	}
	if got, want := w, io.WriteCloser(nil); !cmp.Equal(got, want) {
		t.Errorf("ErrEncoder(...).NewWriter() = %v, want %v", got, want)
	}
}

func TestErrDecoder(t *testing.T) {
	t.Parallel()

	// Arrange
	testErr := errors.New("test error")
	sut := encodingtest.ErrDecoder(testErr)

	// Act
	r, err := sut.DecodeRequest(strings.NewReader(""))

	// Assert
	if got, want := err, testErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("ErrDecoder(...).NewReader() error = %v, want %v", got, want)
	}
	if got, want := r, io.ReadCloser(nil); !cmp.Equal(got, want) {
		t.Errorf("ErrDecoder(...).NewReader() = %v, want %v", got, want)
	}
}

func TestErrCoding(t *testing.T) {
	t.Parallel()

	// Arrange
	testErr := errors.New("test error")
	sut := encodingtest.ErrCoding("br", testErr)

	// Act
	_, writeErr := sut.Encoder.EncodeResponse(io.Discard)
	_, readErr := sut.Decoder.DecodeRequest(strings.NewReader(""))

	// Assert
	if got, want := writeErr, testErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("ErrCoding(...).Encoder.NewWriter() error = %v, want %v", got, want)
	}
	if got, want := readErr, testErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("ErrCoding(...).Decoder.NewReader() error = %v, want %v", got, want)
	}
	if got, want := sut.Name, "br"; !cmp.Equal(got, want) {
		t.Errorf("ErrCoding(...).Name = %v, want %v", got, want)
	}
}
