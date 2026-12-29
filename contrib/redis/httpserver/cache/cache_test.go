package cache_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/redis/go-redis/v9"

	"github.com/bitwizeshift/go-http-middleware/httpserver/cache"

	rediscache "github.com/bitwizeshift/go-http-middleware/contrib/redis/httpserver/cache"
)

// start is the instant at which the clock of each Redis server in this file
// starts.
var start = time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

// newServer returns a Redis server whose clock reads start, and whose keys
// expire by that clock.
func newServer(t *testing.T) *miniredis.Miniredis {
	t.Helper()
	server := miniredis.RunT(t)
	server.SetTime(start)
	server.ClockTTL(true)
	return server
}

// newClient returns a client of server that closes when the test ends.
func newClient(t *testing.T, server *miniredis.Miniredis) *redis.Client {
	t.Helper()
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	return client
}

// setAll writes each of values to c for ttl, and fails the test if c refuses.
func setAll(t *testing.T, c cache.Cache, values map[string][]byte, ttl time.Duration) {
	t.Helper()
	for key, value := range values {
		if err := c.Set(t.Context(), key, value, ttl); err != nil {
			t.Fatalf("Cache.Set(%q) = %v, want nil", key, err)
		}
	}
}

// valuesOf returns the value of each key that server holds.
func valuesOf(t *testing.T, server *miniredis.Miniredis) map[string][]byte {
	t.Helper()
	values := make(map[string][]byte)
	for _, key := range server.Keys() {
		value, err := server.Get(key)
		if err != nil {
			t.Fatalf("Miniredis.Get(%q) = %v, want nil", key, err)
		}
		values[key] = []byte(value)
	}
	return values
}

// errCommands returns a [rediscache.Commands] that fails every command with
// err.
func errCommands(err error) rediscache.Commands {
	return failedCommands{err: err}
}

type failedCommands struct {
	err error
}

func (fc failedCommands) Get(context.Context, string) *redis.StringCmd {
	return redis.NewStringResult("", fc.err)
}

func (fc failedCommands) Set(context.Context, string, any, time.Duration) *redis.StatusCmd {
	return redis.NewStatusResult("", fc.err)
}

var _ rediscache.Commands = (*failedCommands)(nil)

func TestRedisCache_Get(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		before  map[string][]byte
		elapsed time.Duration
		key     string
		want    []byte
		wantErr error
	}{
		{
			name:    "Hit",
			before:  map[string][]byte{"k": []byte("v")},
			elapsed: 0,
			key:     "k",
			want:    []byte("v"),
			wantErr: nil,
		},
		{
			name:    "BinaryValue",
			before:  map[string][]byte{"k": {0x00, 0xff, '\r', '\n', 0x80}},
			elapsed: 0,
			key:     "k",
			want:    []byte{0x00, 0xff, '\r', '\n', 0x80},
			wantErr: nil,
		},
		{
			name:    "Miss",
			before:  map[string][]byte{"k": []byte("v")},
			elapsed: 0,
			key:     "other",
			want:    nil,
			wantErr: cache.ErrCacheMiss,
		},
		{
			name:    "BeforeExpiry",
			before:  map[string][]byte{"k": []byte("v")},
			elapsed: time.Minute - time.Millisecond,
			key:     "k",
			want:    []byte("v"),
			wantErr: nil,
		},
		{
			name:    "Expired",
			before:  map[string][]byte{"k": []byte("v")},
			elapsed: time.Minute,
			key:     "k",
			want:    nil,
			wantErr: cache.ErrCacheMiss,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			server := newServer(t)
			sut := &rediscache.RedisCache{Client: newClient(t, server)}
			setAll(t, sut, tc.before, time.Minute)
			server.SetTime(start.Add(tc.elapsed))
			ctx := t.Context()

			// Act
			value, err := sut.Get(ctx, tc.key)

			// Assert
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("RedisCache.Get(...) = %v, want %v", got, want)
			}
			if got, want := value, tc.want; !cmp.Equal(got, want) {
				t.Errorf("RedisCache.Get(...) = %q, want %q", got, want)
			}
		})
	}
}

func TestRedisCache_Get_WithClientErr_ReturnsErr(t *testing.T) {
	t.Parallel()

	// Arrange
	testErr := errors.New("test error")
	sut := &rediscache.RedisCache{Client: errCommands(testErr)}
	ctx := t.Context()

	// Act
	value, err := sut.Get(ctx, "k")

	// Assert
	if got, want := err, testErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("RedisCache.Get(...) = %v, want %v", got, want)
	}
	if got, want := value, []byte(nil); !cmp.Equal(got, want) {
		t.Errorf("RedisCache.Get(...) = %q, want %q", got, want)
	}
}

func TestRedisCache_Set(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		before  map[string][]byte
		value   []byte
		ttl     time.Duration
		want    map[string][]byte
		wantTTL time.Duration
		wantErr error
	}{
		{
			name:    "Stored",
			before:  nil,
			value:   []byte("v"),
			ttl:     time.Minute,
			want:    map[string][]byte{"k": []byte("v")},
			wantTTL: time.Minute,
			wantErr: nil,
		},
		{
			name:    "Replaces",
			before:  map[string][]byte{"k": []byte("old")},
			value:   []byte("new"),
			ttl:     time.Minute,
			want:    map[string][]byte{"k": []byte("new")},
			wantTTL: time.Minute,
			wantErr: nil,
		},
		{
			name:    "KeepsOtherKey",
			before:  map[string][]byte{"other": []byte("o")},
			value:   []byte("v"),
			ttl:     time.Minute,
			want:    map[string][]byte{"k": []byte("v"), "other": []byte("o")},
			wantTTL: time.Minute,
			wantErr: nil,
		},
		{
			name:    "MillisecondTTL",
			before:  nil,
			value:   []byte("v"),
			ttl:     1500 * time.Millisecond,
			want:    map[string][]byte{"k": []byte("v")},
			wantTTL: 1500 * time.Millisecond,
			wantErr: nil,
		},
		{
			name:    "ZeroTTL",
			before:  nil,
			value:   []byte("v"),
			ttl:     0,
			want:    map[string][]byte{},
			wantTTL: 0,
			wantErr: rediscache.ErrInvalidTTL,
		},
		{
			name:    "NegativeTTL",
			before:  map[string][]byte{"k": []byte("old")},
			value:   []byte("new"),
			ttl:     redis.KeepTTL,
			want:    map[string][]byte{"k": []byte("old")},
			wantTTL: time.Hour,
			wantErr: rediscache.ErrInvalidTTL,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			server := newServer(t)
			sut := &rediscache.RedisCache{Client: newClient(t, server)}
			setAll(t, sut, tc.before, time.Hour)
			ctx := t.Context()

			// Act
			err := sut.Set(ctx, "k", tc.value, tc.ttl)
			values := valuesOf(t, server)
			ttl := server.TTL("k")

			// Assert
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("RedisCache.Set(...) = %v, want %v", got, want)
			}
			if got, want := values, tc.want; !cmp.Equal(got, want) {
				t.Errorf("RedisCache.Set(...) values = diff (-want +got):\n%s", cmp.Diff(want, got))
			}
			if got, want := ttl, tc.wantTTL; !cmp.Equal(got, want) {
				t.Errorf("RedisCache.Set(...) TTL = %v, want %v", got, want)
			}
		})
	}
}

func TestRedisCache_Set_WithClientErr_ReturnsErr(t *testing.T) {
	t.Parallel()

	// Arrange
	testErr := errors.New("test error")
	sut := &rediscache.RedisCache{Client: errCommands(testErr)}
	value := []byte("v")
	ctx := t.Context()

	// Act
	err := sut.Set(ctx, "k", value, time.Minute)

	// Assert
	if got, want := err, testErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("RedisCache.Set(...) = %v, want %v", got, want)
	}
}
