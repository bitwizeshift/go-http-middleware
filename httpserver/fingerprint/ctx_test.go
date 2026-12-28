package fingerprint_test

import (
	"context"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/bitwizeshift/go-http-middleware/httpserver/fingerprint"
)

func TestWithFingerprint(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()

	// Act
	ctx = fingerprint.WithFingerprint(ctx, "abc")
	got, ok := fingerprint.FingerprintFrom(ctx)

	// Assert
	if got, want := ok, true; !cmp.Equal(got, want) {
		t.Fatalf("FingerprintFrom() ok = %v, want %v", got, want)
	}
	if got, want := got, "abc"; !cmp.Equal(got, want) {
		t.Errorf("FingerprintFrom() = %q, want %q", got, want)
	}
}

func TestFingerprintFrom(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		ctx    context.Context
		want   string
		wantOK bool
	}{
		{
			name:   "Present",
			ctx:    fingerprint.WithFingerprint(context.Background(), "abc"),
			want:   "abc",
			wantOK: true,
		},
		{
			name:   "Absent",
			ctx:    context.Background(),
			want:   "",
			wantOK: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			ctx := tc.ctx

			// Act
			got, ok := fingerprint.FingerprintFrom(ctx)

			// Assert
			if got, want := ok, tc.wantOK; !cmp.Equal(got, want) {
				t.Fatalf("FingerprintFrom() ok = %v, want %v", got, want)
			}
			if got, want := got, tc.want; !cmp.Equal(got, want) {
				t.Errorf("FingerprintFrom() = %q, want %q", got, want)
			}
		})
	}
}
