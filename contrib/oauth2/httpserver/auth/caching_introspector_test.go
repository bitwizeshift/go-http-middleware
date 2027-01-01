package auth_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	oauth2auth "github.com/bitwizeshift/go-http-middleware/contrib/oauth2/httpserver/auth"
	oauth2authtest "github.com/bitwizeshift/go-http-middleware/contrib/oauth2/httpserver/auth/authtest"
	"github.com/bitwizeshift/go-http-middleware/httpserver/cache"
	"github.com/bitwizeshift/go-http-middleware/httpserver/cache/cachetest"
)

// recordingPolicy is an [oauth2auth.CacheErrorPolicy] that stores the last
// error of each operation.
type recordingPolicy struct {
	getErr error
	setErr error
}

func (rp *recordingPolicy) OnGetError(_ context.Context, err error) { rp.getErr = err }

func (rp *recordingPolicy) OnSetError(_ context.Context, err error) { rp.setErr = err }

var _ oauth2auth.CacheErrorPolicy = (*recordingPolicy)(nil)

// introspect calls introspector with token, and fails t if the call fails.
func introspect(t testing.TB, introspector oauth2auth.Introspector, token string) {
	t.Helper()

	if _, err := introspector.Introspect(t.Context(), token); err != nil {
		t.Fatalf("Introspect(...) error = %v, want nil", err)
	}
}

// cacheHolding returns a cache that holds value for the key of token.
func cacheHolding(t testing.TB, token, value string) cache.Cache {
	t.Helper()

	sum := sha256.Sum256([]byte(token))
	key := hex.EncodeToString(sum[:])
	mc := &cache.MemoryCache{}
	if err := mc.Set(t.Context(), key, []byte(value), time.Hour); err != nil {
		t.Fatalf("MemoryCache.Set(...) error = %v, want nil", err)
	}
	return mc
}

func TestCachingIntrospector_Introspect(t *testing.T) {
	t.Parallel()

	// A synctest bubble starts at this time.
	now := time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC).Unix()
	errNotCached := errors.New("not cached")
	testCases := []struct {
		name    string
		stored  oauth2auth.TokenInfo
		elapsed time.Duration
		prefix  string
		token   string
		want    oauth2auth.TokenInfo
		wantErr error
	}{
		{
			name: "AllFields",
			stored: oauth2auth.TokenInfo{
				Active:   true,
				Subject:  "user-1",
				Scope:    "read write",
				ClientID: "client-1",
				Issuer:   "https://issuer.example",
				Audience: []string{"api", "admin"},
				Expires:  now + 3600,
			},
			elapsed: 0,
			prefix:  "a:",
			token:   "token",
			want: oauth2auth.TokenInfo{
				Active:   true,
				Subject:  "user-1",
				Scope:    "read write",
				ClientID: "client-1",
				Issuer:   "https://issuer.example",
				Audience: []string{"api", "admin"},
				Expires:  now + 3600,
			},
			wantErr: nil,
		}, {
			name:    "BeforeTTL",
			stored:  oauth2auth.TokenInfo{Active: true, Subject: "user-1"},
			elapsed: time.Minute - time.Nanosecond,
			prefix:  "a:",
			token:   "token",
			want:    oauth2auth.TokenInfo{Active: true, Subject: "user-1"},
			wantErr: nil,
		}, {
			name:    "AfterTTL",
			stored:  oauth2auth.TokenInfo{Active: true, Subject: "user-1"},
			elapsed: time.Minute,
			prefix:  "a:",
			token:   "token",
			want:    oauth2auth.TokenInfo{},
			wantErr: errNotCached,
		}, {
			name:    "AfterTTLBeforeTokenExpiry",
			stored:  oauth2auth.TokenInfo{Active: true, Expires: now + 3600},
			elapsed: time.Minute,
			prefix:  "a:",
			token:   "token",
			want:    oauth2auth.TokenInfo{},
			wantErr: errNotCached,
		}, {
			name:    "BeforeTokenExpiry",
			stored:  oauth2auth.TokenInfo{Active: true, Expires: now + 30},
			elapsed: 30*time.Second - time.Nanosecond,
			prefix:  "a:",
			token:   "token",
			want:    oauth2auth.TokenInfo{Active: true, Expires: now + 30},
			wantErr: nil,
		}, {
			name:    "AfterTokenExpiryBeforeTTL",
			stored:  oauth2auth.TokenInfo{Active: true, Expires: now + 30},
			elapsed: 30 * time.Second,
			prefix:  "a:",
			token:   "token",
			want:    oauth2auth.TokenInfo{},
			wantErr: errNotCached,
		}, {
			name:    "InactiveToken",
			stored:  oauth2auth.TokenInfo{Active: false},
			elapsed: 0,
			prefix:  "a:",
			token:   "token",
			want:    oauth2auth.TokenInfo{},
			wantErr: errNotCached,
		}, {
			name:    "OtherToken",
			stored:  oauth2auth.TokenInfo{Active: true, Subject: "user-1"},
			elapsed: 0,
			prefix:  "a:",
			token:   "other",
			want:    oauth2auth.TokenInfo{},
			wantErr: errNotCached,
		}, {
			name:    "OtherPrefix",
			stored:  oauth2auth.TokenInfo{Active: true, Subject: "user-1"},
			elapsed: 0,
			prefix:  "b:",
			token:   "token",
			want:    oauth2auth.TokenInfo{},
			wantErr: errNotCached,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				// Arrange
				shared := &cache.MemoryCache{}
				introspect(t, &oauth2auth.CachingIntrospector{
					Introspector: oauth2authtest.Introspector(tc.stored),
					Cache:        shared,
					TTL:          time.Minute,
					Prefix:       "a:",
				}, "token")
				time.Sleep(tc.elapsed)
				sut := &oauth2auth.CachingIntrospector{
					Introspector: oauth2authtest.ErrIntrospector(errNotCached),
					Cache:        shared,
					TTL:          time.Minute,
					Prefix:       tc.prefix,
				}
				ctx := t.Context()

				// Act
				info, err := sut.Introspect(ctx, tc.token)

				// Assert
				if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
					t.Fatalf("CachingIntrospector.Introspect(...) error = %v, want %v", got, want)
				}
				if got, want := info, tc.want; !cmp.Equal(got, want, cmpopts.EquateEmpty()) {
					t.Errorf("CachingIntrospector.Introspect(...) mismatch (-want +got):\n%s", cmp.Diff(want, got, cmpopts.EquateEmpty()))
				}
			})
		})
	}
}

func TestCachingIntrospector_Introspect_NotCached_ReportsCacheErrors(t *testing.T) {
	t.Parallel()

	testErr := errors.New("test error")

	testCases := []struct {
		name         string
		introspector oauth2auth.Introspector
		cache        cache.Cache
		want         oauth2auth.TokenInfo
		wantErr      error
		wantGetErr   error
		wantSetErr   error
	}{
		{
			name:         "CacheMiss",
			introspector: oauth2auth.IntrospectorFunc(tokenAsSubject),
			cache:        &cache.MemoryCache{},
			want:         oauth2auth.TokenInfo{Active: true, Subject: "token"},
			wantErr:      nil,
			wantGetErr:   nil,
			wantSetErr:   nil,
		}, {
			name:         "CacheFails",
			introspector: oauth2auth.IntrospectorFunc(tokenAsSubject),
			cache:        cachetest.ErrCache(testErr),
			want:         oauth2auth.TokenInfo{Active: true, Subject: "token"},
			wantErr:      nil,
			wantGetErr:   testErr,
			wantSetErr:   testErr,
		}, {
			name:         "SetFails",
			introspector: oauth2auth.IntrospectorFunc(tokenAsSubject),
			cache:        cachetest.SetErrCache(testErr),
			want:         oauth2auth.TokenInfo{Active: true, Subject: "token"},
			wantErr:      nil,
			wantGetErr:   nil,
			wantSetErr:   testErr,
		}, {
			name:         "MalformedEntry",
			introspector: oauth2auth.IntrospectorFunc(tokenAsSubject),
			cache:        cacheHolding(t, "token", `{`),
			want:         oauth2auth.TokenInfo{Active: true, Subject: "token"},
			wantErr:      nil,
			wantGetErr:   io.ErrUnexpectedEOF,
			wantSetErr:   nil,
		}, {
			name:         "InvalidUTF8",
			introspector: oauth2authtest.Introspector(oauth2auth.TokenInfo{Active: true, Subject: "\xff"}),
			cache:        &cache.MemoryCache{},
			want:         oauth2auth.TokenInfo{Active: true, Subject: "\xff"},
			wantErr:      nil,
			wantGetErr:   nil,
			wantSetErr:   cmpopts.AnyError,
		}, {
			name:         "InactiveToken",
			introspector: oauth2authtest.Introspector(oauth2auth.TokenInfo{Active: false}),
			cache:        cachetest.SetErrCache(testErr),
			want:         oauth2auth.TokenInfo{Active: false},
			wantErr:      nil,
			wantGetErr:   nil,
			wantSetErr:   nil,
		}, {
			name:         "ExpiredToken",
			introspector: oauth2authtest.Introspector(oauth2auth.TokenInfo{Active: true, Expires: 1}),
			cache:        cachetest.SetErrCache(testErr),
			want:         oauth2auth.TokenInfo{Active: true, Expires: 1},
			wantErr:      nil,
			wantGetErr:   nil,
			wantSetErr:   nil,
		}, {
			name:         "IntrospectorFails",
			introspector: oauth2authtest.ErrIntrospector(testErr),
			cache:        &cache.MemoryCache{},
			want:         oauth2auth.TokenInfo{},
			wantErr:      testErr,
			wantGetErr:   nil,
			wantSetErr:   nil,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			policy := &recordingPolicy{}
			sut := &oauth2auth.CachingIntrospector{
				Introspector: tc.introspector,
				Cache:        tc.cache,
				TTL:          time.Minute,
				ErrorPolicy:  policy,
			}
			ctx := t.Context()

			// Act
			info, err := sut.Introspect(ctx, "token")

			// Assert
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("CachingIntrospector.Introspect(...) error = %v, want %v", got, want)
			}
			if got, want := policy.getErr, tc.wantGetErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("CachingIntrospector.Introspect(...) get error = %v, want %v", got, want)
			}
			if got, want := policy.setErr, tc.wantSetErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("CachingIntrospector.Introspect(...) set error = %v, want %v", got, want)
			}
			if got, want := info, tc.want; !cmp.Equal(got, want) {
				t.Errorf("CachingIntrospector.Introspect(...) mismatch (-want +got):\n%s", cmp.Diff(want, got))
			}
		})
	}
}
