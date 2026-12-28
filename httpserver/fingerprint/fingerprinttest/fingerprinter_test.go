package fingerprinttest_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/bitwizeshift/go-http-middleware/httpserver/fingerprint/fingerprinttest"
)

func TestFingerprinter(t *testing.T) {
	t.Parallel()

	// Arrange
	sut := fingerprinttest.FixedFingerprinter("abc")
	r := httptest.NewRequest(http.MethodGet, "/", nil)

	// Act
	got, err := sut.Fingerprint(r)

	// Assert
	if got, want := err, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("Fingerprinter().Fingerprint() error = %v, want %v", got, want)
	}
	if got, want := got, "abc"; !cmp.Equal(got, want) {
		t.Errorf("Fingerprinter().Fingerprint() = %q, want %q", got, want)
	}
}

func TestErrFingerprinter(t *testing.T) {
	t.Parallel()

	// Arrange
	testErr := errors.New("test error")
	sut := fingerprinttest.ErrFingerprinter(testErr)
	r := httptest.NewRequest(http.MethodGet, "/", nil)

	// Act
	got, err := sut.Fingerprint(r)

	// Assert
	if got, want := err, testErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("ErrFingerprinter().Fingerprint() error = %v, want %v", got, want)
	}
	if got, want := got, ""; !cmp.Equal(got, want) {
		t.Errorf("ErrFingerprinter().Fingerprint() = %q, want %q", got, want)
	}
}

func TestSource(t *testing.T) {
	t.Parallel()

	// Arrange
	sut := fingerprinttest.FixedSource("value")
	r := httptest.NewRequest(http.MethodGet, "/", nil)

	// Act
	got, err := sut.Read(r)

	// Assert
	if got, want := err, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("Source().Read() error = %v, want %v", got, want)
	}
	if got, want := got, "value"; !cmp.Equal(got, want) {
		t.Errorf("Source().Read() = %q, want %q", got, want)
	}
}

func TestErrSource(t *testing.T) {
	t.Parallel()

	// Arrange
	testErr := errors.New("test error")
	sut := fingerprinttest.ErrSource(testErr)
	r := httptest.NewRequest(http.MethodGet, "/", nil)

	// Act
	got, err := sut.Read(r)

	// Assert
	if got, want := err, testErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("ErrSource().Read() error = %v, want %v", got, want)
	}
	if got, want := got, ""; !cmp.Equal(got, want) {
		t.Errorf("ErrSource().Read() = %q, want %q", got, want)
	}
}
