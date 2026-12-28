package requestidtest_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/bitwizeshift/go-http-middleware/httpserver/requestid/requestidtest"
)

func TestFixedGenerator_AnyCall_ReturnsID(t *testing.T) {
	t.Parallel()

	// Arrange
	wantID := "request-id"
	sut := requestidtest.FixedGenerator(wantID)

	// Act
	id := sut.GenerateID()

	// Assert
	if got, want := id, wantID; !cmp.Equal(got, want) {
		t.Errorf("FixedGenerator(...).GenerateID() = %v, want %v", got, want)
	}
}
