package cache_test

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/bitwizeshift/go-http-middleware/httpserver/cache"
)

// set writes value to key in c for ttl, and fails the test if c refuses.
func set(t *testing.T, c cache.Cache, key string, value []byte, ttl time.Duration) {
	t.Helper()
	if err := c.Set(t.Context(), key, value, ttl); err != nil {
		t.Fatalf("Cache.Set(%q) = %v, want nil", key, err)
	}
}

func TestMemoryCache_Get(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		elapsed time.Duration
		key     string
		ttl     time.Duration
		lookup  string
		want    []byte
		wantErr error
	}{
		{
			name:    "Present",
			elapsed: 30 * time.Second,
			key:     "k",
			ttl:     time.Minute,
			lookup:  "k",
			want:    []byte("v"),
			wantErr: nil,
		},
		{
			name:    "Absent",
			elapsed: 0,
			key:     "k",
			ttl:     time.Minute,
			lookup:  "other",
			want:    nil,
			wantErr: cache.ErrCacheMiss,
		},
		{
			name:    "BeforeExpiry",
			elapsed: time.Minute - time.Nanosecond,
			key:     "k",
			ttl:     time.Minute,
			lookup:  "k",
			want:    []byte("v"),
			wantErr: nil,
		},
		{
			name:    "Expired",
			elapsed: time.Minute,
			key:     "k",
			ttl:     time.Minute,
			lookup:  "k",
			want:    nil,
			wantErr: cache.ErrCacheMiss,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				// Arrange
				sut := &cache.MemoryCache{}
				set(t, sut, tc.key, []byte("v"), tc.ttl)
				time.Sleep(tc.elapsed)
				ctx := context.Background()

				// Act
				value, err := sut.Get(ctx, tc.lookup)

				// Assert
				if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
					t.Fatalf("MemoryCache.Get(...) = %v, want %v", got, want)
				}
				if got, want := value, tc.want; !cmp.Equal(got, want) {
					t.Errorf("MemoryCache.Get(...) = %q, want %q", got, want)
				}
			})
		})
	}
}

func TestMemoryCache_Set(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		before  map[string][]byte
		elapsed time.Duration
		key     string
		value   []byte
		lookup  string
		want    []byte
		wantErr error
	}{
		{
			name:    "Replaces",
			before:  map[string][]byte{"k": []byte("old")},
			elapsed: 0,
			key:     "k",
			value:   []byte("new"),
			lookup:  "k",
			want:    []byte("new"),
			wantErr: nil,
		},
		{
			name: "SweepsExpired",
			before: map[string][]byte{
				"a": []byte("a"),
				"b": []byte("b"),
			},
			elapsed: time.Minute,
			key:     "d",
			value:   []byte("d"),
			lookup:  "a",
			want:    nil,
			wantErr: cache.ErrCacheMiss,
		},
		{
			name: "KeepsLive",
			before: map[string][]byte{
				"a": []byte("a"),
				"b": []byte("b"),
			},
			elapsed: 30 * time.Second,
			key:     "d",
			value:   []byte("d"),
			lookup:  "a",
			want:    []byte("a"),
			wantErr: nil,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				// Arrange
				sut := &cache.MemoryCache{}
				for key, value := range tc.before {
					set(t, sut, key, value, time.Minute)
				}
				time.Sleep(tc.elapsed)
				ctx := context.Background()

				// Act
				setErr := sut.Set(ctx, tc.key, tc.value, time.Minute)
				value, err := sut.Get(ctx, tc.lookup)

				// Assert
				if got, want := setErr, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
					t.Fatalf("MemoryCache.Set(...) = %v, want %v", got, want)
				}
				if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
					t.Fatalf("MemoryCache.Get(%q) = %v, want %v", tc.lookup, got, want)
				}
				if got, want := value, tc.want; !cmp.Equal(got, want) {
					t.Errorf("MemoryCache.Get(%q) = %q, want %q", tc.lookup, got, want)
				}
			})
		})
	}
}
