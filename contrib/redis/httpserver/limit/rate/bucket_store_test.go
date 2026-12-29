package rate_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/redis/go-redis/v9"

	"github.com/bitwizeshift/go-http-middleware/httpserver/limit/rate"

	redisrate "github.com/bitwizeshift/go-http-middleware/contrib/redis/httpserver/limit/rate"
)

// recordAll records the instant of each key of full in store, and fails the
// test if store does not record it.
func recordAll(t *testing.T, store rate.BucketStore, full map[string]time.Time) {
	t.Helper()
	for key, next := range full {
		swapped, err := store.CompareAndSwap(context.Background(), key, time.Time{}, next)
		if err != nil {
			t.Fatalf("BucketStore.CompareAndSwap(%q) = %v, want nil", key, err)
		}
		if !swapped {
			t.Fatalf("BucketStore.CompareAndSwap(%q) = false, want true", key)
		}
	}
}

func TestRedisBucketStore_Load(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		before  map[string]time.Time
		now     time.Time
		key     string
		want    time.Time
		wantNow time.Time
		wantErr error
	}{
		{
			name:    "Recorded",
			before:  map[string]time.Time{"a": afterStart(30*time.Second + 123456789*time.Nanosecond)},
			now:     afterStart(5250 * time.Millisecond),
			key:     "a",
			want:    afterStart(30*time.Second + 123456789*time.Nanosecond),
			wantNow: afterStart(5250 * time.Millisecond),
			wantErr: nil,
		},
		{
			name:    "NotRecorded",
			before:  nil,
			now:     afterStart(5 * time.Second),
			key:     "a",
			want:    time.Time{},
			wantNow: afterStart(5 * time.Second),
			wantErr: nil,
		},
		{
			name:    "KeyedByEntity",
			before:  map[string]time.Time{"a": afterStart(10 * time.Second), "b": afterStart(20 * time.Second)},
			now:     afterStart(5 * time.Second),
			key:     "b",
			want:    afterStart(20 * time.Second),
			wantNow: afterStart(5 * time.Second),
			wantErr: nil,
		},
		{
			name:    "RecordedUntilFull",
			before:  map[string]time.Time{"a": afterStart(10*time.Second + time.Nanosecond)},
			now:     afterStart(10 * time.Second),
			key:     "a",
			want:    afterStart(10*time.Second + time.Nanosecond),
			wantNow: afterStart(10 * time.Second),
			wantErr: nil,
		},
		{
			name:    "DiscardedWhenFull",
			before:  map[string]time.Time{"a": afterStart(10 * time.Second)},
			now:     afterStart(10 * time.Second),
			key:     "a",
			want:    time.Time{},
			wantNow: afterStart(10 * time.Second),
			wantErr: nil,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			server := newServer(t)
			sut := &redisrate.RedisBucketStore{Scripter: newClient(t, server)}
			recordAll(t, sut, tc.before)
			server.SetTime(tc.now)
			ctx := context.Background()

			// Act
			full, now, err := sut.Load(ctx, tc.key)

			// Assert
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("RedisBucketStore.Load(...) = %v, want %v", got, want)
			}
			if got, want := full, tc.want; !cmp.Equal(got, want) {
				t.Errorf("RedisBucketStore.Load(...) full = %v, want %v", got, want)
			}
			if got, want := now, tc.wantNow; !cmp.Equal(got, want) {
				t.Errorf("RedisBucketStore.Load(...) now = %v, want %v", got, want)
			}
		})
	}
}

func TestRedisBucketStore_Load_WithoutInstant_ReturnsErr(t *testing.T) {
	t.Parallel()

	testErr := errors.New("test error")
	testCases := []struct {
		name     string
		scripter redis.Scripter
		want     time.Time
		wantNow  time.Time
		wantErr  error
	}{
		{
			name:     "ClientErr",
			scripter: errScripter(testErr),
			want:     time.Time{},
			wantNow:  time.Time{},
			wantErr:  testErr,
		},
		{
			name:     "ShortReply",
			scripter: replyScripter([]any{"946684830000000000"}),
			want:     time.Time{},
			wantNow:  time.Time{},
			wantErr:  redisrate.ErrMalformedReply,
		},
		{
			name:     "NonIntegerInstant",
			scripter: replyScripter([]any{"x", "946684805", "0"}),
			want:     time.Time{},
			wantNow:  time.Time{},
			wantErr:  redisrate.ErrMalformedReply,
		},
		{
			name:     "NonIntegerSeconds",
			scripter: replyScripter([]any{"946684830000000000", "x", "0"}),
			want:     time.Time{},
			wantNow:  time.Time{},
			wantErr:  redisrate.ErrMalformedReply,
		},
		{
			name:     "NonIntegerMicroseconds",
			scripter: replyScripter([]any{"946684830000000000", "946684805", "x"}),
			want:     time.Time{},
			wantNow:  time.Time{},
			wantErr:  redisrate.ErrMalformedReply,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := &redisrate.RedisBucketStore{Scripter: tc.scripter}
			ctx := context.Background()

			// Act
			full, now, err := sut.Load(ctx, "a")

			// Assert
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("RedisBucketStore.Load(...) = %v, want %v", got, want)
			}
			if got, want := full, tc.want; !cmp.Equal(got, want) {
				t.Errorf("RedisBucketStore.Load(...) full = %v, want %v", got, want)
			}
			if got, want := now, tc.wantNow; !cmp.Equal(got, want) {
				t.Errorf("RedisBucketStore.Load(...) now = %v, want %v", got, want)
			}
		})
	}
}

func TestRedisBucketStore_CompareAndSwap(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		before   map[string]time.Time
		old      time.Time
		next     time.Time
		want     bool
		wantFull time.Time
		wantTTL  time.Duration
		wantErr  error
	}{
		{
			name:     "NewKey",
			before:   nil,
			old:      time.Time{},
			next:     afterStart(10 * time.Second),
			want:     true,
			wantFull: afterStart(10 * time.Second),
			wantTTL:  10 * time.Second,
			wantErr:  nil,
		},
		{
			name:     "Swapped",
			before:   map[string]time.Time{"a": afterStart(10 * time.Second)},
			old:      afterStart(10 * time.Second),
			next:     afterStart(20 * time.Second),
			want:     true,
			wantFull: afterStart(20 * time.Second),
			wantTTL:  20 * time.Second,
			wantErr:  nil,
		},
		{
			name:     "Changed",
			before:   map[string]time.Time{"a": afterStart(20 * time.Second)},
			old:      afterStart(10 * time.Second),
			next:     afterStart(30 * time.Second),
			want:     false,
			wantFull: afterStart(20 * time.Second),
			wantTTL:  20 * time.Second,
			wantErr:  nil,
		},
		{
			name:     "ChangedByNanosecond",
			before:   map[string]time.Time{"a": afterStart(10*time.Second + time.Nanosecond)},
			old:      afterStart(10 * time.Second),
			next:     afterStart(20 * time.Second),
			want:     false,
			wantFull: afterStart(10*time.Second + time.Nanosecond),
			wantTTL:  10*time.Second + time.Millisecond,
			wantErr:  nil,
		},
		{
			name:     "AlreadyRecorded",
			before:   map[string]time.Time{"a": afterStart(20 * time.Second)},
			old:      time.Time{},
			next:     afterStart(10 * time.Second),
			want:     false,
			wantFull: afterStart(20 * time.Second),
			wantTTL:  20 * time.Second,
			wantErr:  nil,
		},
		{
			name:     "NotRecorded",
			before:   nil,
			old:      afterStart(10 * time.Second),
			next:     afterStart(20 * time.Second),
			want:     false,
			wantFull: time.Time{},
			wantTTL:  0,
			wantErr:  nil,
		},
		{
			name:     "OtherKeyIgnored",
			before:   map[string]time.Time{"b": afterStart(20 * time.Second)},
			old:      time.Time{},
			next:     afterStart(10 * time.Second),
			want:     true,
			wantFull: afterStart(10 * time.Second),
			wantTTL:  10 * time.Second,
			wantErr:  nil,
		},
		{
			name:     "ExpiryRoundsUp",
			before:   nil,
			old:      time.Time{},
			next:     afterStart(10*time.Second + time.Nanosecond),
			want:     true,
			wantFull: afterStart(10*time.Second + time.Nanosecond),
			wantTTL:  10*time.Second + time.Millisecond,
			wantErr:  nil,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			server := newServer(t)
			sut := &redisrate.RedisBucketStore{Scripter: newClient(t, server)}
			recordAll(t, sut, tc.before)
			ctx := context.Background()

			// Act
			swapped, err := sut.CompareAndSwap(ctx, "a", tc.old, tc.next)
			full, _, loadErr := sut.Load(ctx, "a")
			ttl := server.TTL("{a}:bucket")

			// Assert
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("RedisBucketStore.CompareAndSwap(...) = %v, want %v", got, want)
			}
			if got, want := loadErr, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("RedisBucketStore.Load(...) = %v, want %v", got, want)
			}
			if got, want := swapped, tc.want; !cmp.Equal(got, want) {
				t.Errorf("RedisBucketStore.CompareAndSwap(...) = %t, want %t", got, want)
			}
			if got, want := full, tc.wantFull; !cmp.Equal(got, want) {
				t.Errorf("RedisBucketStore.Load(...) full = %v, want %v", got, want)
			}
			if got, want := ttl, tc.wantTTL; !cmp.Equal(got, want) {
				t.Errorf("RedisBucketStore.CompareAndSwap(...) TTL = %v, want %v", got, want)
			}
		})
	}
}

func TestRedisBucketStore_CompareAndSwap_WithClientErr_ReturnsErr(t *testing.T) {
	t.Parallel()

	// Arrange
	testErr := errors.New("test error")
	sut := &redisrate.RedisBucketStore{Scripter: errScripter(testErr)}
	old := time.Time{}
	next := afterStart(10 * time.Second)
	ctx := context.Background()

	// Act
	swapped, err := sut.CompareAndSwap(ctx, "a", old, next)

	// Assert
	if got, want := err, testErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("RedisBucketStore.CompareAndSwap(...) = %v, want %v", got, want)
	}
	if got, want := swapped, false; !cmp.Equal(got, want) {
		t.Errorf("RedisBucketStore.CompareAndSwap(...) = %t, want %t", got, want)
	}
}

func TestRedisBucketStore_WithTokenBucket(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		before  []use
		now     time.Duration
		want    rate.Decision
		wantErr error
	}{
		{
			name:   "Allowed",
			before: []use{{key: "a", at: 0}},
			now:    0,
			want: rate.Decision{
				Allowed:   true,
				Limit:     3,
				Remaining: 1,
				Reset:     afterStart(20 * time.Second),
				Now:       afterStart(0),
				Window:    30 * time.Second,
			},
			wantErr: nil,
		},
		{
			name:   "Refused",
			before: []use{{key: "a", at: 0}, {key: "a", at: 0}, {key: "a", at: 0}},
			now:    0,
			want: rate.Decision{
				Allowed:   false,
				Limit:     3,
				Remaining: 0,
				Reset:     afterStart(10 * time.Second),
				Now:       afterStart(0),
				Window:    30 * time.Second,
			},
			wantErr: nil,
		},
		{
			name:   "Refilled",
			before: []use{{key: "a", at: 0}, {key: "a", at: 0}, {key: "a", at: 0}},
			now:    10 * time.Second,
			want: rate.Decision{
				Allowed:   true,
				Limit:     3,
				Remaining: 0,
				Reset:     afterStart(40 * time.Second),
				Now:       afterStart(10 * time.Second),
				Window:    30 * time.Second,
			},
			wantErr: nil,
		},
		{
			name:   "FullAfterIdle",
			before: []use{{key: "a", at: 0}, {key: "a", at: 0}, {key: "a", at: 0}},
			now:    100 * time.Second,
			want: rate.Decision{
				Allowed:   true,
				Limit:     3,
				Remaining: 2,
				Reset:     afterStart(110 * time.Second),
				Now:       afterStart(100 * time.Second),
				Window:    30 * time.Second,
			},
			wantErr: nil,
		},
		{
			name:   "OtherKey",
			before: []use{{key: "b", at: 0}, {key: "b", at: 0}, {key: "b", at: 0}},
			now:    0,
			want: rate.Decision{
				Allowed:   true,
				Limit:     3,
				Remaining: 2,
				Reset:     afterStart(10 * time.Second),
				Now:       afterStart(0),
				Window:    30 * time.Second,
			},
			wantErr: nil,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			server := newServer(t)
			sut := &rate.TokenBucket{
				Store:    &redisrate.RedisBucketStore{Scripter: newClient(t, server)},
				Capacity: 3,
				Interval: 10 * time.Second,
			}
			limitAll(t, server, sut, tc.before)
			server.SetTime(afterStart(tc.now))
			ctx := context.Background()

			// Act
			decision, err := sut.Limit(ctx, "a")

			// Assert
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("TokenBucket.Limit(...) = %v, want %v", got, want)
			}
			if got, want := decision, tc.want; !cmp.Equal(got, want) {
				t.Errorf("TokenBucket.Limit(...) = diff (-want +got):\n%s", cmp.Diff(want, got))
			}
		})
	}
}

func TestRedisBucketStore_WithManyClients_AllowsCapacity(t *testing.T) {
	t.Parallel()

	// Arrange
	const clients = 4
	const usesPerClient = 25
	server := newServer(t)
	limiters := make([]rate.Limiter, clients)
	for i := range limiters {
		limiters[i] = &rate.TokenBucket{
			Store:    &redisrate.RedisBucketStore{Scripter: newClient(t, server)},
			Capacity: 10,
			Interval: time.Second,
		}
	}
	ctx := context.Background()
	allowed := make([]bool, clients*usesPerClient)
	errs := make([]error, clients*usesPerClient)
	var wg sync.WaitGroup

	// Act
	for i := range allowed {
		wg.Go(func() {
			decision, err := limiters[i%clients].Limit(ctx, "a")
			allowed[i], errs[i] = decision.Allowed, err
		})
	}
	wg.Wait()
	err := errors.Join(errs...)
	counts := make(map[bool]int)
	for _, ok := range allowed {
		counts[ok]++
	}

	// Assert
	if got, want := err, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("TokenBucket.Limit(...) = %v, want %v", got, want)
	}
	if got, want := counts, map[bool]int{true: 10, false: 90}; !cmp.Equal(got, want) {
		t.Errorf("TokenBucket.Limit(...) allowed = %v, want %v", got, want)
	}
}
