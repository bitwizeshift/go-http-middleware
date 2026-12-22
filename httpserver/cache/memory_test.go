package cache_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/bitwizeshift/go-http-middleware/httpserver/cache"
)

// now is the instant that every fixed clock in this file reports.
var now = time.Unix(100, 0)

func fixedClock(times ...time.Time) func() time.Time {
	if len(times) == 0 {
		return nil
	}
	i := 0
	return func() time.Time {
		current := times[i]
		i = (i + 1) % len(times)
		return current
	}
}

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
		times   []time.Time
		key     string
		ttl     time.Duration
		lookup  string
		want    []byte
		wantErr error
	}{
		{
			name:    "Present",
			times:   []time.Time{now, now.Add(30 * time.Second)},
			key:     "k",
			ttl:     time.Minute,
			lookup:  "k",
			want:    []byte("v"),
			wantErr: nil,
		},
		{
			name:    "Absent",
			times:   []time.Time{now},
			key:     "k",
			ttl:     time.Minute,
			lookup:  "other",
			want:    nil,
			wantErr: cache.ErrCacheMiss,
		},
		{
			name:    "BeforeExpiry",
			times:   []time.Time{now, now.Add(time.Minute - time.Nanosecond)},
			key:     "k",
			ttl:     time.Minute,
			lookup:  "k",
			want:    []byte("v"),
			wantErr: nil,
		},
		{
			name:    "Expired",
			times:   []time.Time{now, now.Add(time.Minute)},
			key:     "k",
			ttl:     time.Minute,
			lookup:  "k",
			want:    nil,
			wantErr: cache.ErrCacheMiss,
		},
		{
			name:    "NilClock",
			key:     "k",
			ttl:     time.Hour,
			lookup:  "k",
			want:    []byte("v"),
			wantErr: nil,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			clock := fixedClock(tc.times...)
			sut := &cache.MemoryCache{Clock: clock}
			set(t, sut, tc.key, []byte("v"), tc.ttl)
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
	}
}

func TestMemoryCache_Set(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		before  map[string][]byte
		times   []time.Time
		key     string
		value   []byte
		lookup  string
		want    []byte
		wantErr error
	}{
		{
			name:    "Replaces",
			before:  map[string][]byte{"k": []byte("old")},
			times:   []time.Time{now},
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
				"c": []byte("c"),
			},
			times:   []time.Time{now, now, now.Add(time.Minute)},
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
				"c": []byte("c"),
			},
			times:   []time.Time{now, now, now, now.Add(30 * time.Second)},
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

			// Arrange
			clock := fixedClock(tc.times...)
			sut := &cache.MemoryCache{Clock: clock}
			for key, value := range tc.before {
				set(t, sut, key, value, time.Minute)
			}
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
	}
}
