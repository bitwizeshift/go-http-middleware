package authtest_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/bitwizeshift/go-http-middleware/httpclient/auth"
	"github.com/bitwizeshift/go-http-middleware/httpclient/auth/authtest"
)

// readTokens returns the tokens of count calls to source. It stops at the first
// error.
func readTokens(ctx context.Context, source auth.TokenSource, count int) ([]auth.Token, error) {
	var tokens []auth.Token
	for range count {
		token, err := source.Token(ctx)
		if err != nil {
			return tokens, err
		}
		tokens = append(tokens, token)
	}
	return tokens, nil
}

func TestErrTokenSource(t *testing.T) {
	t.Parallel()

	// Arrange
	testErr := errors.New("test error")
	ctx := context.Background()
	sut := authtest.ErrTokenSource(testErr)

	// Act
	token, err := sut.Token(ctx)

	// Assert
	if got, want := err, testErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("ErrTokenSource(...).Token(...) error = %v, want %v", got, want)
	}
	if got, want := token, (auth.Token{}); !cmp.Equal(got, want) {
		t.Errorf("ErrTokenSource(...).Token(...) = %v, want %v", got, want)
	}
}

func TestSequenceTokenSource(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		tokens []auth.Token
		want   []auth.Token
	}{
		{
			name:   "OneToken",
			tokens: []auth.Token{{Value: "first"}},
			want:   []auth.Token{{Value: "first"}, {Value: "first"}, {Value: "first"}},
		}, {
			name:   "LastTokenRepeats",
			tokens: []auth.Token{{Value: "first"}, {Value: "second"}},
			want:   []auth.Token{{Value: "first"}, {Value: "second"}, {Value: "second"}},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			ctx := context.Background()
			sut := authtest.SequenceTokenSource(tc.tokens...)

			// Act
			tokens, err := readTokens(ctx, sut, len(tc.want))

			// Assert
			if got, want := err, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("SequenceTokenSource(...).Token(...) error = %v, want %v", got, want)
			}
			if got, want := tokens, tc.want; !cmp.Equal(got, want) {
				t.Errorf("SequenceTokenSource(...).Token(...) mismatch (-want +got):\n%s", cmp.Diff(want, got))
			}
		})
	}
}
