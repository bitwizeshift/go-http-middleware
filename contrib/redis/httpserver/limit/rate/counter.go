// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package rate

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/bitwizeshift/go-http-middleware/httpserver/limit/rate"
)

var (
	// ErrMalformedReply is the error that [RedisCounter.Count] and
	// [RedisBucketStore.Load] wrap when the reply from Redis does not hold the
	// values that the script returns.
	ErrMalformedReply = errors.New("malformed reply")

	// ErrInvalidPeriod is the error that [RedisCounter.Count] wraps when the
	// Period of the counter is less than one microsecond.
	ErrInvalidPeriod = errors.New("invalid period")
)

// countScript records one use in the hash KEYS[1], in the window of ARGV[1]
// microseconds that holds the current time of the Redis clock. The hash holds
// the index of its window since the Unix epoch, and the counts of that window
// and the window before it. The first use in a window gives the hash a lifetime
// of ARGV[2] milliseconds.
//
// It returns the two counts, the index, and the current time in microseconds
// since the Unix epoch.
var countScript = redis.NewScript(`
local time = redis.call('TIME')
local now = tonumber(time[1]) * 1000000 + tonumber(time[2])
local index = math.floor(now / tonumber(ARGV[1]))

local window = redis.call('HMGET', KEYS[1], 'index', 'current', 'previous')
local recorded = tonumber(window[1] or '-1')
local current = tonumber(window[2] or '0')
local previous = tonumber(window[3] or '0')

if recorded == index - 1 then
  previous = current
  current = 0
elseif recorded ~= index then
  previous = 0
  current = 0
end
current = current + 1

redis.call('HSET', KEYS[1], 'index', index, 'current', current, 'previous', previous)
if current == 1 then
  redis.call('PEXPIRE', KEYS[1], ARGV[2])
end
return {current, previous, index, now}
`)

// RedisCounter is a [rate.Counter] that records uses in Redis.
//
// Each process that shares Scripter and Period records into the same windows.
// The clock of Redis selects the window, so the clocks of the processes may
// differ. Redis keeps the counts of a key for two periods after the first use
// in a window.
//
// RedisCounter requires Redis 5 or later.
type RedisCounter struct {
	// Scripter runs the script that records a use. Any go-redis client
	// satisfies it, including [redis.Client], [redis.ClusterClient],
	// [redis.Ring], and [redis.UniversalClient].
	Scripter redis.Scripter

	// Period is the length of one window, in whole microseconds. A fraction of
	// a microsecond is discarded. It must be at least one microsecond.
	Period time.Duration
}

// Count records one use of key in the window that holds the current time, and
// returns the [rate.Usage] of key after that use. It returns the error of
// Scripter if the script cannot run, an error that wraps [ErrInvalidPeriod] if
// Period is less than one microsecond, and an error that wraps
// [ErrMalformedReply] if the reply does not hold the usage.
func (rc *RedisCounter) Count(ctx context.Context, key string) (rate.Usage, error) {
	if rc.Period < time.Microsecond {
		return rate.Usage{}, fmt.Errorf("redis count: %w: %v", ErrInvalidPeriod, rc.Period)
	}
	lifetime := (2 * rc.Period).Milliseconds()
	reply, err := countScript.Run(ctx, rc.Scripter, rc.keys(key), rc.Period.Microseconds(), lifetime).Int64Slice()
	if err != nil {
		return rate.Usage{}, err
	}
	if len(reply) != 4 {
		return rate.Usage{}, fmt.Errorf("redis count: %w: %d values", ErrMalformedReply, len(reply))
	}
	return rc.usage(reply[0], reply[1], reply[2], reply[3]), nil
}

// keys returns the Redis key of the windows of key. The braces make a cluster
// hash on key alone.
func (rc *RedisCounter) keys(key string) []string {
	return []string{"{" + key + "}:window"}
}

// usage reports the counts of window index at now, in microseconds since the
// Unix epoch, as a [rate.Usage].
func (rc *RedisCounter) usage(current, previous, index, now int64) rate.Usage {
	period := rc.Period.Microseconds()
	return rate.Usage{
		Current:  current,
		Previous: previous,
		Start:    time.UnixMicro(index * period),
		Reset:    time.UnixMicro((index + 1) * period),
		Now:      time.UnixMicro(now),
	}
}

var _ rate.Counter = (*RedisCounter)(nil)
