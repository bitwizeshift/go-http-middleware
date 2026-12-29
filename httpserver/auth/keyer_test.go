package auth_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bitwizeshift/go-http-middleware/httpserver/auth"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

func TestSubjectKeyer(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		ctx     context.Context
		want    string
		wantErr error
	}{
		{
			name:    "SubjectWithID",
			ctx:     auth.WithSubject(context.Background(), auth.Subject{ID: "alice"}),
			want:    "subject:alice",
			wantErr: nil,
		},
		{
			name:    "SubjectWithoutID",
			ctx:     auth.WithSubject(context.Background(), auth.Subject{Scopes: []string{"read"}}),
			want:    "",
			wantErr: auth.ErrUnauthenticated,
		},
		{
			name:    "NoSubject",
			ctx:     context.Background(),
			want:    "",
			wantErr: auth.ErrUnauthenticated,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := auth.SubjectKeyer()
			r := httptest.NewRequestWithContext(tc.ctx, http.MethodGet, "/", nil)

			// Act
			key, err := sut.Key(r)

			// Assert
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("SubjectKeyer().Key(...) = %v, want %v", got, want)
			}
			if got, want := key, tc.want; !cmp.Equal(got, want) {
				t.Errorf("SubjectKeyer().Key(...) = %q, want %q", got, want)
			}
		})
	}
}
