// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package rate

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/bitwizeshift/go-http-middleware/httpserver/limit/rate"
)

// loadScript returns the value of KEYS[1], or an empty string if there is
// none, and the seconds and microseconds of the Redis clock.
var loadScript = redis.NewScript(`
local full = redis.call('GET', KEYS[1]) or ''
local now = redis.call('TIME')
return {full, now[1], now[2]}
`)

// swapScript sets KEYS[1] to ARGV[2] if its value is still ARGV[1], where an
// empty string matches a key that does not exist. The key then expires at
// ARGV[3] milliseconds since the Unix epoch. It returns 1 if it set the key,
// and 0 if it did not.
//
// It compares the values as strings, because a Lua number cannot hold a count
// of nanoseconds since the Unix epoch exactly.
var swapScript = redis.NewScript(`
local full = redis.call('GET', KEYS[1]) or ''
if full ~= ARGV[1] then
  return 0
end
redis.call('SET', KEYS[1], ARGV[2])
redis.call('PEXPIREAT', KEYS[1], ARGV[3])
return 1
`)

// RedisBucketStore is a [rate.BucketStore] that records instants in Redis.
//
// Each process that shares Scripter shares the bucket of each key. The clock
// of Redis gives the current time, and Redis discards each instant when it
// passes.
type RedisBucketStore struct {
	// Scripter runs the scripts that load and swap an instant. Any go-redis
	// client satisfies it, including [redis.Client], [redis.ClusterClient],
	// [redis.Ring], and [redis.UniversalClient].
	Scripter redis.Scripter
}

// Load returns the instant that is recorded for key, or the zero time if there
// is none, and the current time by the clock of Redis. It returns the error of
// Scripter if the script cannot run, and an error that wraps
// [ErrMalformedReply] if the reply does not hold an instant and a time.
func (rbs *RedisBucketStore) Load(ctx context.Context, key string) (full, now time.Time, err error) {
	reply, err := loadScript.Run(ctx, rbs.Scripter, rbs.keys(key)).StringSlice()
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	if len(reply) != 3 {
		return time.Time{}, time.Time{}, fmt.Errorf("redis load: %w: %d values", ErrMalformedReply, len(reply))
	}
	if full, err = rbs.decode(reply[0]); err != nil {
		return time.Time{}, time.Time{}, err
	}
	if now, err = rbs.clock(reply[1], reply[2]); err != nil {
		return time.Time{}, time.Time{}, err
	}
	return full, now, nil
}

// CompareAndSwap records next for key if the recorded instant is still old,
// and reports whether it did. It returns the error of Scripter if the script
// cannot run.
func (rbs *RedisBucketStore) CompareAndSwap(ctx context.Context, key string, old, next time.Time) (bool, error) {
	return swapScript.Run(ctx, rbs.Scripter, rbs.keys(key),
		rbs.encode(old), rbs.encode(next), rbs.expiry(next),
	).Bool()
}

// keys returns the Redis key of the bucket of key. The braces make a cluster
// hash on key alone, as they do for [RedisCounter].
func (rbs *RedisBucketStore) keys(key string) []string {
	return []string{"{" + key + "}:bucket"}
}

// encode returns t as nanoseconds since the Unix epoch, or an empty string if t
// is the zero time.
func (rbs *RedisBucketStore) encode(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return strconv.FormatInt(t.UnixNano(), 10)
}

// decode returns the time that encode returned value for.
func (rbs *RedisBucketStore) decode(value string) (time.Time, error) {
	if value == "" {
		return time.Time{}, nil
	}
	nanos, err := rbs.parse(value)
	if err != nil {
		return time.Time{}, err
	}
	return time.Unix(0, nanos), nil
}

// clock returns the time that a reply to the Redis TIME command holds.
func (rbs *RedisBucketStore) clock(seconds, micros string) (time.Time, error) {
	sec, err := rbs.parse(seconds)
	if err != nil {
		return time.Time{}, err
	}
	usec, err := rbs.parse(micros)
	if err != nil {
		return time.Time{}, err
	}
	return time.Unix(sec, usec*int64(time.Microsecond)), nil
}

// parse returns the integer that value holds.
func (rbs *RedisBucketStore) parse(value string) (int64, error) {
	n, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("redis load: %w: %w", ErrMalformedReply, err)
	}
	return n, nil
}

// expiry returns t in milliseconds since the Unix epoch, rounded up so that a
// key never expires before t.
func (rbs *RedisBucketStore) expiry(t time.Time) int64 {
	return t.Add(time.Millisecond - time.Nanosecond).UnixMilli()
}

var _ rate.BucketStore = (*RedisBucketStore)(nil)
