package fingerprint_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/bitwizeshift/go-http-middleware/httpserver/fingerprint"
)

func TestKeyer(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		ctx     context.Context
		want    string
		wantErr error
	}{
		{
			name:    "Present",
			ctx:     fingerprint.WithFingerprint(context.Background(), "abc"),
			want:    "fingerprint:abc",
			wantErr: nil,
		},
		{
			name:    "Absent",
			ctx:     context.Background(),
			want:    "",
			wantErr: fingerprint.ErrNoFingerprint,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := fingerprint.Keyer()
			r := httptest.NewRequestWithContext(tc.ctx, http.MethodGet, "/", nil)

			// Act
			got, err := sut.Key(r)

			// Assert
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("Keyer().Key() error = %v, want %v", got, want)
			}
			if got, want := got, tc.want; !cmp.Equal(got, want) {
				t.Errorf("Keyer().Key() = %q, want %q", got, want)
			}
		})
	}
}
