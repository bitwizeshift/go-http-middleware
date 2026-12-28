package requestid_test

import (
	"strings"
	"testing"

	"github.com/bitwizeshift/go-http-middleware/httpserver/requestid"
	"github.com/google/go-cmp/cmp"
)

func TestUUIDV4Generator_SubsequentGeneration_DifferentValues(t *testing.T) {
	t.Parallel()

	// Arrange
	sut := requestid.UUIDV4Generator()

	// Act
	id1 := sut.GenerateID()
	id2 := sut.GenerateID()

	// Assert
	if got, want := (id1 == id2), false; !cmp.Equal(got, want) {
		t.Errorf("UUIDV4Generator().GenerateID() = %v == %v, want unique", id1, id2)
	}
}

func TestUUIDV7Generator_SubsequentGeneration_DifferentValues(t *testing.T) {
	t.Parallel()

	// Arrange
	sut := requestid.UUIDV7Generator()

	// Act
	id1 := sut.GenerateID()
	id2 := sut.GenerateID()

	// Assert
	if got, want := (id1 == id2), false; !cmp.Equal(got, want) {
		t.Errorf("UUIDV4Generator().GenerateID() = %v == %v, want unique", id1, id2)
	}
}

func containsAlphabet(str, alphabet string) bool {
	for _, ch := range str {
		if !strings.Contains(alphabet, string(ch)) {
			return false
		}
	}
	return true
}

func TestRandomID(t *testing.T) {
	t.Parallel()

	// Arrange
	testCases := []struct {
		name     string
		length   int
		alphabet string
	}{
		{
			name:     "Short",
			length:   8,
			alphabet: "ABCDEFG",
		}, {
			name:     "Long",
			length:   32,
			alphabet: "ABCDEFGHIJKLMNOPQRSTUVWXYZ",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := requestid.RandomID(tc.length, tc.alphabet)

			// Act
			id := sut.GenerateID()

			// Assert
			if got, want := len(id), tc.length; !cmp.Equal(got, want) {
				t.Errorf("RandomID(...).GenerateID() = %d, want %d", got, want)
			}
			if got, want := containsAlphabet(id, tc.alphabet), true; !cmp.Equal(got, want) {
				t.Errorf("RandomID(...).GenerateID() contains only alphabet = %v, want %v", got, want)
			}
		})
	}
}

func TestRandomID_SubsequentGeneration_DifferentValues(t *testing.T) {
	t.Parallel()

	// Arrange
	sut := requestid.RandomID(0, "")

	// Act
	id1 := sut.GenerateID()
	id2 := sut.GenerateID()

	// Assert
	if got, want := (id1 == id2), false; !cmp.Equal(got, want) {
		t.Errorf("RandomID().GenerateID() = %v == %v, want unique", id1, id2)
	}
}
