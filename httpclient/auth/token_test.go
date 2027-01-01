package auth_test

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/bitwizeshift/go-http-middleware/httpclient/auth"
	"github.com/bitwizeshift/go-http-middleware/httpclient/auth/authtest"
)

// fetchTokens gets count tokens from source with concurrent calls. It returns
// the joined errors of the calls.
func fetchTokens(ctx context.Context, source auth.TokenSource, count int) ([]auth.Token, error) {
	tokens := make([]auth.Token, count)
	errs := make([]error, count)
	var wg sync.WaitGroup
	for i := range count {
		wg.Go(func() {
			tokens[i], errs[i] = source.Token(ctx)
		})
	}
	wg.Wait()
	return tokens, errors.Join(errs...)
}

func TestTokenSourceFunc(t *testing.T) {
	t.Parallel()

	testErr := errors.New("test error")

	testCases := []struct {
		name    string
		token   auth.Token
		err     error
		want    auth.Token
		wantErr error
	}{
		{
			name:    "ReturnsToken",
			token:   auth.Token{Value: "token"},
			err:     nil,
			want:    auth.Token{Value: "token"},
			wantErr: nil,
		}, {
			name:    "ReturnsError",
			token:   auth.Token{},
			err:     testErr,
			want:    auth.Token{},
			wantErr: testErr,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			ctx := context.Background()
			sut := auth.TokenSourceFunc(func(context.Context) (auth.Token, error) {
				return tc.token, tc.err
			})

			// Act
			token, err := sut.Token(ctx)

			// Assert
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("TokenSourceFunc(...).Token(...) error = %v, want %v", got, want)
			}
			if got, want := token, tc.want; !cmp.Equal(got, want) {
				t.Errorf("TokenSourceFunc(...).Token(...) = %v, want %v", got, want)
			}
		})
	}
}

func TestFixedToken(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()
	sut := auth.FixedToken("token")

	// Act
	token, err := sut.Token(ctx)

	// Assert
	if got, want := err, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("FixedToken(...).Token(...) error = %v, want %v", got, want)
	}
	if got, want := token, (auth.Token{Value: "token"}); !cmp.Equal(got, want) {
		t.Errorf("FixedToken(...).Token(...) = %v, want %v", got, want)
	}
}

func TestReuseTokenSource(t *testing.T) {
	t.Parallel()

	// The clock of a synctest bubble starts at this time.
	start := time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC)
	expiry := start.Add(time.Hour)
	testErr := errors.New("test error")

	testCases := []struct {
		name    string
		source  auth.TokenSource
		elapsed time.Duration
		want    auth.Token
		wantErr error
	}{
		{
			name: "NoExpiry",
			source: authtest.SequenceTokenSource(
				auth.Token{Value: "first"},
				auth.Token{Value: "second"},
			),
			elapsed: 24 * time.Hour,
			want:    auth.Token{Value: "first"},
			wantErr: nil,
		}, {
			name: "BeforeExpiry",
			source: authtest.SequenceTokenSource(
				auth.Token{Value: "first", Expiry: expiry},
				auth.Token{Value: "second"},
			),
			elapsed: time.Hour - time.Nanosecond,
			want:    auth.Token{Value: "first", Expiry: expiry},
			wantErr: nil,
		}, {
			name: "AtExpiry",
			source: authtest.SequenceTokenSource(
				auth.Token{Value: "first", Expiry: expiry},
				auth.Token{Value: "second"},
			),
			elapsed: time.Hour,
			want:    auth.Token{Value: "second"},
			wantErr: nil,
		}, {
			name: "AfterExpiry",
			source: authtest.SequenceTokenSource(
				auth.Token{Value: "first", Expiry: expiry},
				auth.Token{Value: "second"},
			),
			elapsed: 2 * time.Hour,
			want:    auth.Token{Value: "second"},
			wantErr: nil,
		}, {
			name: "EmptyTokenAfterExpiry",
			source: authtest.SequenceTokenSource(
				auth.Token{Value: "first", Expiry: expiry},
				auth.Token{},
			),
			elapsed: time.Hour,
			want:    auth.Token{},
			wantErr: auth.ErrEmptyAuthToken,
		}, {
			name:    "SourceFails",
			source:  authtest.ErrTokenSource(testErr),
			elapsed: 0,
			want:    auth.Token{},
			wantErr: testErr,
		}, {
			name:    "EmptyToken",
			source:  auth.FixedToken(""),
			elapsed: 0,
			want:    auth.Token{},
			wantErr: auth.ErrEmptyAuthToken,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				// Arrange
				ctx := context.Background()
				sut := auth.ReuseTokenSource(tc.source)
				_, _ = sut.Token(ctx)
				time.Sleep(tc.elapsed)

				// Act
				token, err := sut.Token(ctx)

				// Assert
				if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
					t.Fatalf("ReuseTokenSource(...).Token(...) error = %v, want %v", got, want)
				}
				if got, want := token, tc.want; !cmp.Equal(got, want) {
					t.Errorf("ReuseTokenSource(...).Token(...) = %v, want %v", got, want)
				}
			})
		})
	}
}

func TestReuseTokenSource_ConcurrentCalls_ReturnSameToken(t *testing.T) {
	t.Parallel()

	// Arrange
	const calls = 10
	ctx := context.Background()
	first := auth.Token{Value: "first"}
	second := auth.Token{Value: "second"}
	wantTokens := slices.Repeat([]auth.Token{first}, calls)
	source := authtest.SequenceTokenSource(first, second)
	sut := auth.ReuseTokenSource(source)

	// Act
	tokens, err := fetchTokens(ctx, sut, calls)

	// Assert
	if got, want := err, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("ReuseTokenSource(...).Token(...) error = %v, want %v", got, want)
	}
	if got, want := tokens, wantTokens; !cmp.Equal(got, want) {
		t.Errorf("ReuseTokenSource(...).Token(...) mismatch (-want +got):\n%s", cmp.Diff(want, got))
	}
}
