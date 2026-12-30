// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package ratetest

import (
	"context"
	"sync"
	"time"

	"github.com/bitwizeshift/go-http-middleware/httpserver/limit/rate"
)

// FixedBucketStore returns a [rate.BucketStore] that reports full and the
// current time for every key, and completes every swap without a change to
// full.
func FixedBucketStore(full time.Time) rate.BucketStore {
	return bucketStore{full: full}
}

type bucketStore struct {
	full time.Time
}

func (bs bucketStore) Load(context.Context, string) (full, now time.Time, err error) {
	return bs.full, time.Now(), nil
}

func (bs bucketStore) CompareAndSwap(context.Context, string, time.Time, time.Time) (bool, error) {
	return true, nil
}

var _ rate.BucketStore = (*bucketStore)(nil)

// ContendedBucketStore returns a [rate.BucketStore] in which other uses of
// every key win each swap until they have recorded all of others. The store
// reports full first, and then each of others in order. It completes every
// swap after the last of others.
func ContendedBucketStore(full time.Time, others ...time.Time) rate.BucketStore {
	return &contendedBucketStore{full: full, others: others}
}

type contendedBucketStore struct {
	mu     sync.Mutex
	full   time.Time
	others []time.Time
}

func (cbs *contendedBucketStore) Load(context.Context, string) (full, now time.Time, err error) {
	cbs.mu.Lock()
	defer cbs.mu.Unlock()

	return cbs.full, time.Now(), nil
}

func (cbs *contendedBucketStore) CompareAndSwap(context.Context, string, time.Time, time.Time) (bool, error) {
	cbs.mu.Lock()
	defer cbs.mu.Unlock()

	if len(cbs.others) == 0 {
		return true, nil
	}
	cbs.full, cbs.others = cbs.others[0], cbs.others[1:]
	return false, nil
}

var _ rate.BucketStore = (*contendedBucketStore)(nil)

// SkewedBucketStore returns a [rate.BucketStore] that wraps store, and whose
// clock is ahead of the clock of store by skew.
func SkewedBucketStore(store rate.BucketStore, skew time.Duration) rate.BucketStore {
	return skewedBucketStore{BucketStore: store, skew: skew}
}

type skewedBucketStore struct {
	rate.BucketStore
	skew time.Duration
}

func (sbs skewedBucketStore) Load(ctx context.Context, key string) (full, now time.Time, err error) {
	full, now, err = sbs.BucketStore.Load(ctx, key)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	return full, now.Add(sbs.skew), nil
}

var _ rate.BucketStore = (*skewedBucketStore)(nil)

// DelayedBucketStore returns a [rate.BucketStore] that wraps store, and waits
// for delay before each operation.
func DelayedBucketStore(store rate.BucketStore, delay time.Duration) rate.BucketStore {
	return delayedBucketStore{store: store, delay: delay}
}

type delayedBucketStore struct {
	store rate.BucketStore
	delay time.Duration
}

func (dbs delayedBucketStore) Load(ctx context.Context, key string) (full, now time.Time, err error) {
	time.Sleep(dbs.delay)
	return dbs.store.Load(ctx, key)
}

func (dbs delayedBucketStore) CompareAndSwap(ctx context.Context, key string, old, next time.Time) (bool, error) {
	time.Sleep(dbs.delay)
	return dbs.store.CompareAndSwap(ctx, key, old, next)
}

var _ rate.BucketStore = (*delayedBucketStore)(nil)

// ErrBucketStore returns a [rate.BucketStore] that holds no instant, and fails
// every operation with err.
func ErrBucketStore(err error) rate.BucketStore {
	return errBucketStore{err: err}
}

type errBucketStore struct {
	err error
}

func (ebs errBucketStore) Load(context.Context, string) (full, now time.Time, err error) {
	return time.Time{}, time.Time{}, ebs.err
}

func (ebs errBucketStore) CompareAndSwap(context.Context, string, time.Time, time.Time) (bool, error) {
	return false, ebs.err
}

var _ rate.BucketStore = (*errBucketStore)(nil)

// ErrSwapBucketStore returns a [rate.BucketStore] that reports no instant for
// every key, and fails every swap with err.
func ErrSwapBucketStore(err error) rate.BucketStore {
	return errSwapBucketStore{err: err}
}

type errSwapBucketStore struct {
	err error
}

func (esbs errSwapBucketStore) Load(context.Context, string) (full, now time.Time, err error) {
	return time.Time{}, time.Now(), nil
}

func (esbs errSwapBucketStore) CompareAndSwap(context.Context, string, time.Time, time.Time) (bool, error) {
	return false, esbs.err
}

var _ rate.BucketStore = (*errSwapBucketStore)(nil)
