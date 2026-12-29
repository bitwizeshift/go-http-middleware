package rate_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/redis/go-redis/v9"

	"github.com/bitwizeshift/go-http-middleware/httpserver/limit/rate"

	redisrate "github.com/bitwizeshift/go-http-middleware/contrib/redis/httpserver/limit/rate"
)

// start is the instant at which the clock of each Redis server in this package
// starts. It is also the start of a one-minute window.
var start = time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

// afterStart returns the instant d after start.
func afterStart(d time.Duration) time.Time {
	return start.Add(d)
}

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

// use is one recorded use of key at the instant that is at after start.
type use struct {
	key string
	at  time.Duration
}

// limitAll records each of uses with limiter at its instant on the clock of
// server, and fails the test if limiter fails.
func limitAll(t *testing.T, server *miniredis.Miniredis, limiter rate.Limiter, uses []use) {
	t.Helper()
	for _, u := range uses {
		server.SetTime(afterStart(u.at))
		if _, err := limiter.Limit(context.Background(), u.key); err != nil {
			t.Fatalf("Limiter.Limit(%q) = %v, want nil", u.key, err)
		}
	}
}

// countAll records each of uses with counter at its instant on the clock of
// server, and fails the test if counter fails.
func countAll(t *testing.T, server *miniredis.Miniredis, counter rate.Counter, uses []use) {
	t.Helper()
	for _, u := range uses {
		server.SetTime(afterStart(u.at))
		if _, err := counter.Count(context.Background(), u.key); err != nil {
			t.Fatalf("Counter.Count(%q) = %v, want nil", u.key, err)
		}
	}
}

// evaler answers one script call.
type evaler interface {
	eval(keys []string, args []any) *redis.Cmd
}

// scripter is a [redis.Scripter] that answers every script call with its
// evaler.
type scripter struct {
	evaler
}

func (s scripter) Eval(_ context.Context, _ string, keys []string, args ...any) *redis.Cmd {
	return s.eval(keys, args)
}

func (s scripter) EvalSha(_ context.Context, _ string, keys []string, args ...any) *redis.Cmd {
	return s.eval(keys, args)
}

func (s scripter) EvalRO(_ context.Context, _ string, keys []string, args ...any) *redis.Cmd {
	return s.eval(keys, args)
}

func (s scripter) EvalShaRO(_ context.Context, _ string, keys []string, args ...any) *redis.Cmd {
	return s.eval(keys, args)
}

func (s scripter) ScriptExists(context.Context, ...string) *redis.BoolSliceCmd {
	return redis.NewBoolSliceResult(nil, nil)
}

func (s scripter) ScriptLoad(context.Context, string) *redis.StringCmd {
	return redis.NewStringResult("", nil)
}

var _ redis.Scripter = scripter{}

// errScripter returns a [redis.Scripter] that fails every script call with err.
func errScripter(err error) redis.Scripter {
	return scripter{errEvaler{err: err}}
}

type errEvaler struct {
	err error
}

func (ee errEvaler) eval([]string, []any) *redis.Cmd {
	return redis.NewCmdResult(nil, ee.err)
}

// replyScripter returns a [redis.Scripter] that answers every script call
// with reply.
func replyScripter(reply []any) redis.Scripter {
	return scripter{replyEvaler{reply: reply}}
}

type replyEvaler struct {
	reply []any
}

func (re replyEvaler) eval([]string, []any) *redis.Cmd {
	return redis.NewCmdResult(re.reply, nil)
}

func TestRedisCounter(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		period  time.Duration
		before  []use
		key     string
		now     time.Duration
		want    rate.Usage
		wantTTL time.Duration
		wantErr error
	}{
		{
			name:   "FirstUse",
			period: time.Minute,
			before: nil,
			key:    "a",
			now:    30 * time.Second,
			want: rate.Usage{
				Current:  1,
				Previous: 0,
				Start:    afterStart(0),
				Reset:    afterStart(60 * time.Second),
				Now:      afterStart(30 * time.Second),
			},
			wantTTL: 2 * time.Minute,
			wantErr: nil,
		},
		{
			name:   "RepeatUse",
			period: time.Minute,
			before: []use{{key: "a", at: 10 * time.Second}, {key: "a", at: 20 * time.Second}},
			key:    "a",
			now:    30 * time.Second,
			want: rate.Usage{
				Current:  3,
				Previous: 0,
				Start:    afterStart(0),
				Reset:    afterStart(60 * time.Second),
				Now:      afterStart(30 * time.Second),
			},
			wantTTL: 100 * time.Second,
			wantErr: nil,
		},
		{
			name:   "CarriesPrevious",
			period: time.Minute,
			before: []use{{key: "a", at: 10 * time.Second}, {key: "a", at: 20 * time.Second}},
			key:    "a",
			now:    70 * time.Second,
			want: rate.Usage{
				Current:  1,
				Previous: 2,
				Start:    afterStart(60 * time.Second),
				Reset:    afterStart(120 * time.Second),
				Now:      afterStart(70 * time.Second),
			},
			wantTTL: 2 * time.Minute,
			wantErr: nil,
		},
		{
			name:   "KeepsPrevious",
			period: time.Minute,
			before: []use{{key: "a", at: 10 * time.Second}, {key: "a", at: 20 * time.Second}, {key: "a", at: 70 * time.Second}},
			key:    "a",
			now:    80 * time.Second,
			want: rate.Usage{
				Current:  2,
				Previous: 2,
				Start:    afterStart(60 * time.Second),
				Reset:    afterStart(120 * time.Second),
				Now:      afterStart(80 * time.Second),
			},
			wantTTL: 110 * time.Second,
			wantErr: nil,
		},
		{
			name:   "SkippedWindow",
			period: time.Minute,
			before: []use{{key: "a", at: 10 * time.Second}},
			key:    "a",
			now:    125 * time.Second,
			want: rate.Usage{
				Current:  1,
				Previous: 0,
				Start:    afterStart(120 * time.Second),
				Reset:    afterStart(180 * time.Second),
				Now:      afterStart(125 * time.Second),
			},
			wantTTL: 2 * time.Minute,
			wantErr: nil,
		},
		{
			name:   "Expired",
			period: time.Minute,
			before: []use{{key: "a", at: 10 * time.Second}},
			key:    "a",
			now:    200 * time.Second,
			want: rate.Usage{
				Current:  1,
				Previous: 0,
				Start:    afterStart(180 * time.Second),
				Reset:    afterStart(240 * time.Second),
				Now:      afterStart(200 * time.Second),
			},
			wantTTL: 2 * time.Minute,
			wantErr: nil,
		},
		{
			name:   "WindowBoundary",
			period: time.Minute,
			before: []use{{key: "a", at: time.Minute - time.Microsecond}},
			key:    "a",
			now:    time.Minute,
			want: rate.Usage{
				Current:  1,
				Previous: 1,
				Start:    afterStart(60 * time.Second),
				Reset:    afterStart(120 * time.Second),
				Now:      afterStart(time.Minute),
			},
			wantTTL: 2 * time.Minute,
			wantErr: nil,
		},
		{
			name:   "KeyedByEntity",
			period: time.Minute,
			before: []use{{key: "b", at: 10 * time.Second}, {key: "b", at: 20 * time.Second}},
			key:    "a",
			now:    30 * time.Second,
			want: rate.Usage{
				Current:  1,
				Previous: 0,
				Start:    afterStart(0),
				Reset:    afterStart(60 * time.Second),
				Now:      afterStart(30 * time.Second),
			},
			wantTTL: 2 * time.Minute,
			wantErr: nil,
		},
		{
			name:   "FractionalPeriod",
			period: 1500*time.Microsecond + 700*time.Nanosecond,
			before: []use{{key: "a", at: 200 * time.Microsecond}},
			key:    "a",
			now:    1700 * time.Microsecond,
			want: rate.Usage{
				Current:  1,
				Previous: 1,
				Start:    afterStart(1500 * time.Microsecond),
				Reset:    afterStart(3000 * time.Microsecond),
				Now:      afterStart(1700 * time.Microsecond),
			},
			wantTTL: 3 * time.Millisecond,
			wantErr: nil,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			server := newServer(t)
			sut := &redisrate.RedisCounter{
				Scripter: newClient(t, server),
				Period:   tc.period,
			}
			countAll(t, server, sut, tc.before)
			server.SetTime(afterStart(tc.now))
			ctx := context.Background()

			// Act
			usage, err := sut.Count(ctx, tc.key)
			ttl := server.TTL("{" + tc.key + "}:window")

			// Assert
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("RedisCounter.Count(...) = %v, want %v", got, want)
			}
			if got, want := usage, tc.want; !cmp.Equal(got, want) {
				t.Errorf("RedisCounter.Count(...) = diff (-want +got):\n%s", cmp.Diff(want, got))
			}
			if got, want := ttl, tc.wantTTL; !cmp.Equal(got, want) {
				t.Errorf("RedisCounter.Count(...) TTL = %v, want %v", got, want)
			}
		})
	}
}

func TestRedisCounter_WithoutUsage_ReturnsErr(t *testing.T) {
	t.Parallel()

	testErr := errors.New("test error")
	testCases := []struct {
		name     string
		scripter redis.Scripter
		period   time.Duration
		want     rate.Usage
		wantErr  error
	}{
		{
			name:     "ZeroPeriod",
			scripter: replyScripter(nil),
			period:   0,
			want:     rate.Usage{},
			wantErr:  redisrate.ErrInvalidPeriod,
		},
		{
			name:     "ShortPeriod",
			scripter: replyScripter(nil),
			period:   999 * time.Nanosecond,
			want:     rate.Usage{},
			wantErr:  redisrate.ErrInvalidPeriod,
		},
		{
			name:     "ClientErr",
			scripter: errScripter(testErr),
			period:   time.Minute,
			want:     rate.Usage{},
			wantErr:  testErr,
		},
		{
			name:     "ShortReply",
			scripter: replyScripter([]any{int64(1)}),
			period:   time.Minute,
			want:     rate.Usage{},
			wantErr:  redisrate.ErrMalformedReply,
		},
		{
			name:     "NonIntegerReply",
			scripter: replyScripter([]any{"a", "b", "c", "d"}),
			period:   time.Minute,
			want:     rate.Usage{},
			wantErr:  cmpopts.AnyError,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := &redisrate.RedisCounter{
				Scripter: tc.scripter,
				Period:   tc.period,
			}
			ctx := context.Background()

			// Act
			usage, err := sut.Count(ctx, "a")

			// Assert
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("RedisCounter.Count(...) = %v, want %v", got, want)
			}
			if got, want := usage, tc.want; !cmp.Equal(got, want) {
				t.Errorf("RedisCounter.Count(...) = diff (-want +got):\n%s", cmp.Diff(want, got))
			}
		})
	}
}

func TestRedisCounter_WithSlidingWindow_UsesRedisClock(t *testing.T) {
	t.Parallel()

	// Arrange
	wantDecision := rate.Decision{
		Allowed:   true,
		Limit:     4,
		Remaining: 1,
		Reset:     afterStart(2 * time.Minute),
		Now:       afterStart(90 * time.Second),
		Window:    time.Minute,
	}
	server := newServer(t)
	sut := &rate.SlidingWindow{
		Counter: &redisrate.RedisCounter{
			Scripter: newClient(t, server),
			Period:   time.Minute,
		},
		Max: 4,
	}
	limitAll(t, server, sut, []use{
		{key: "a", at: 10 * time.Second},
		{key: "a", at: 20 * time.Second},
		{key: "a", at: 80 * time.Second},
	})
	server.SetTime(afterStart(90 * time.Second))
	ctx := context.Background()

	// Act
	decision, err := sut.Limit(ctx, "a")

	// Assert
	if got, want := err, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("SlidingWindow.Limit(...) = %v, want %v", got, want)
	}
	if got, want := decision, wantDecision; !cmp.Equal(got, want) {
		t.Errorf("SlidingWindow.Limit(...) = diff (-want +got):\n%s", cmp.Diff(want, got))
	}
}
