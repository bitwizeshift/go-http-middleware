package requestkeytest_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bitwizeshift/go-http-middleware/httpserver/requestkey/requestkeytest"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

func TestFixedKeyer_Key_ReturnsKey(t *testing.T) {
	t.Parallel()

	// Arrange
	sut := requestkeytest.FixedKeyer("subject:alice")
	r := httptest.NewRequest(http.MethodGet, "/", nil)

	// Act
	key, err := sut.Key(r)

	// Assert
	if got, want := err, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("FixedKeyer(...).Key(...) = %v, want %v", got, want)
	}
	if got, want := key, "subject:alice"; !cmp.Equal(got, want) {
		t.Errorf("FixedKeyer(...).Key(...) = %q, want %q", got, want)
	}
}

func TestErrKeyer_Key_ReturnsErr(t *testing.T) {
	t.Parallel()

	// Arrange
	testErr := errors.New("test error")
	sut := requestkeytest.ErrKeyer(testErr)
	r := httptest.NewRequest(http.MethodGet, "/", nil)

	// Act
	key, err := sut.Key(r)

	// Assert
	if got, want := err, testErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("ErrKeyer(...).Key(...) = %v, want %v", got, want)
	}
	if got, want := key, ""; !cmp.Equal(got, want) {
		t.Errorf("ErrKeyer(...).Key(...) = %q, want %q", got, want)
	}
}
