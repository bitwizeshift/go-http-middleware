package auth_test

import (
	"context"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/bitwizeshift/go-http-middleware/httpserver/auth"
)

func contextWithSubject(t *testing.T, subject auth.Subject) context.Context {
	return auth.WithSubject(t.Context(), subject)
}

func TestSubjectFrom(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		ctx    context.Context
		want   auth.Subject
		wantOK bool
	}{
		{
			name:   "subject present",
			ctx:    contextWithSubject(t, auth.Subject{ID: "user-1", Scopes: []string{"read"}}),
			want:   auth.Subject{ID: "user-1", Scopes: []string{"read"}},
			wantOK: true,
		}, {
			name:   "subject present with neither field",
			ctx:    contextWithSubject(t, auth.Subject{}),
			want:   auth.Subject{},
			wantOK: true,
		}, {
			name:   "subject absent",
			ctx:    t.Context(),
			want:   auth.Subject{},
			wantOK: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			ctx := tc.ctx

			// Act
			subject, ok := auth.SubjectFrom(ctx)

			// Assert
			if got, want := ok, tc.wantOK; !cmp.Equal(got, want) {
				t.Fatalf("SubjectFrom(...) = %v, want %v", got, want)
			}
			if got, want := subject, tc.want; !cmp.Equal(got, want, cmpopts.EquateEmpty()) {
				t.Errorf("SubjectFrom(...) = %v, want %v; diff:\n%s", got, want, cmp.Diff(want, got, cmpopts.EquateEmpty()))
			}
		})
	}
}
