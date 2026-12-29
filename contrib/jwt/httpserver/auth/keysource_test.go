package auth_test

import (
	"context"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	jwtauth "github.com/bitwizeshift/go-http-middleware/contrib/jwt/httpserver/auth"
)

func TestKeySourceFunc_Key(t *testing.T) {
	t.Parallel()

	// Arrange
	sut := jwtauth.KeySourceFunc(func(_ context.Context, kid string) (any, error) {
		return "key:" + kid, nil
	})
	ctx := t.Context()

	// Act
	key, err := sut.Key(ctx, "primary")

	// Assert
	if got, want := err, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("KeySourceFunc.Key(...) error = %v, want %v", got, want)
	}
	if got, want := key, any("key:primary"); !cmp.Equal(got, want) {
		t.Errorf("KeySourceFunc.Key(...) = %v, want %v", got, want)
	}
}

func TestStaticKeys(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		keys    map[string]any
		kid     string
		want    any
		wantErr error
	}{
		{
			name:    "KnownKeyID",
			keys:    map[string]any{"primary": "key-1", "secondary": "key-2"},
			kid:     "secondary",
			want:    "key-2",
			wantErr: nil,
		}, {
			name:    "UnknownKeyID",
			keys:    map[string]any{"primary": "key-1"},
			kid:     "tertiary",
			want:    nil,
			wantErr: jwtauth.ErrUnknownKey,
		}, {
			name:    "EmptyKeyIDOneKey",
			keys:    map[string]any{"primary": "key-1"},
			kid:     "",
			want:    "key-1",
			wantErr: nil,
		}, {
			name:    "EmptyKeyIDSeveralKeys",
			keys:    map[string]any{"primary": "key-1", "secondary": "key-2"},
			kid:     "",
			want:    nil,
			wantErr: jwtauth.ErrUnknownKey,
		}, {
			name:    "NoKeys",
			keys:    nil,
			kid:     "primary",
			want:    nil,
			wantErr: jwtauth.ErrUnknownKey,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := jwtauth.StaticKeys(tc.keys)
			clear(tc.keys)
			ctx := t.Context()

			// Act
			key, err := sut.Key(ctx, tc.kid)

			// Assert
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("StaticKeys(...).Key(...) error = %v, want %v", got, want)
			}
			if got, want := key, tc.want; !cmp.Equal(got, want) {
				t.Errorf("StaticKeys(...).Key(...) = %v, want %v", got, want)
			}
		})
	}
}
