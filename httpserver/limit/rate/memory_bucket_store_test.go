package rate_test

import (
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/bitwizeshift/go-http-middleware/httpserver/limit/rate"
)

// recordFull records full for a new key in store, and fails the test if store
// does not record it.
func recordFull(t *testing.T, store rate.BucketStore, key string, full time.Time) {
	t.Helper()
	swapped, err := store.CompareAndSwap(t.Context(), key, time.Time{}, full)
	if err != nil {
		t.Fatalf("BucketStore.CompareAndSwap(%q) = %v, want nil", key, err)
	}
	if !swapped {
		t.Fatalf("BucketStore.CompareAndSwap(%q) = false, want true", key)
	}
}

// countBools returns the number of times that each value occurs in values.
func countBools(values []bool) map[bool]int {
	counts := make(map[bool]int)
	for _, value := range values {
		counts[value]++
	}
	return counts
}

func TestMemoryBucketStore_Load(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		key     string
		want    time.Time
		wantNow time.Time
		wantErr error
	}{
		{
			name:    "Recorded",
			key:     "a",
			want:    afterStart(10),
			wantNow: afterStart(5),
			wantErr: nil,
		},
		{
			name:    "NotRecorded",
			key:     "b",
			want:    time.Time{},
			wantNow: afterStart(5),
			wantErr: nil,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				// Arrange
				sut := &rate.MemoryBucketStore{}
				recordFull(t, sut, "a", afterStart(10))
				time.Sleep(5 * time.Second)
				ctx := t.Context()

				// Act
				full, now, err := sut.Load(ctx, tc.key)

				// Assert
				if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
					t.Fatalf("MemoryBucketStore.Load(...) = %v, want %v", got, want)
				}
				if got, want := full, tc.want; !cmp.Equal(got, want) {
					t.Errorf("MemoryBucketStore.Load(...) full = %v, want %v", got, want)
				}
				if got, want := now, tc.wantNow; !cmp.Equal(got, want) {
					t.Errorf("MemoryBucketStore.Load(...) now = %v, want %v", got, want)
				}
			})
		})
	}
}

func TestMemoryBucketStore_CompareAndSwap(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		before   map[string]time.Time
		now      time.Time
		key      string
		old      time.Time
		next     time.Time
		lookup   string
		want     bool
		wantFull time.Time
		wantErr  error
	}{
		{
			name:     "NewKey",
			before:   nil,
			now:      afterStart(0),
			key:      "a",
			old:      time.Time{},
			next:     afterStart(10),
			lookup:   "a",
			want:     true,
			wantFull: afterStart(10),
			wantErr:  nil,
		},
		{
			name:     "Match",
			before:   map[string]time.Time{"a": afterStart(10)},
			now:      afterStart(0),
			key:      "a",
			old:      afterStart(10),
			next:     afterStart(20),
			lookup:   "a",
			want:     true,
			wantFull: afterStart(20),
			wantErr:  nil,
		},
		{
			name:     "Changed",
			before:   map[string]time.Time{"a": afterStart(20)},
			now:      afterStart(0),
			key:      "a",
			old:      afterStart(10),
			next:     afterStart(30),
			lookup:   "a",
			want:     false,
			wantFull: afterStart(20),
			wantErr:  nil,
		},
		{
			name:     "AlreadyRecorded",
			before:   map[string]time.Time{"a": afterStart(20)},
			now:      afterStart(0),
			key:      "a",
			old:      time.Time{},
			next:     afterStart(10),
			lookup:   "a",
			want:     false,
			wantFull: afterStart(20),
			wantErr:  nil,
		},
		{
			name:     "NotRecorded",
			before:   nil,
			now:      afterStart(0),
			key:      "a",
			old:      afterStart(10),
			next:     afterStart(20),
			lookup:   "a",
			want:     false,
			wantFull: time.Time{},
			wantErr:  nil,
		},
		{
			name:     "OtherKeyUnchanged",
			before:   map[string]time.Time{"b": afterStart(20)},
			now:      afterStart(0),
			key:      "a",
			old:      time.Time{},
			next:     afterStart(10),
			lookup:   "b",
			want:     true,
			wantFull: afterStart(20),
			wantErr:  nil,
		},
		{
			name:     "SweepsPast",
			before:   map[string]time.Time{"a": afterStart(10), "b": afterStart(10)},
			now:      afterStart(10),
			key:      "c",
			old:      time.Time{},
			next:     afterStart(30),
			lookup:   "a",
			want:     true,
			wantFull: time.Time{},
			wantErr:  nil,
		},
		{
			name:     "SweepRetainsFuture",
			before:   map[string]time.Time{"a": afterStart(30), "b": afterStart(30)},
			now:      afterStart(10),
			key:      "c",
			old:      time.Time{},
			next:     afterStart(40),
			lookup:   "a",
			want:     true,
			wantFull: afterStart(30),
			wantErr:  nil,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				// Arrange
				sut := &rate.MemoryBucketStore{}
				for key, full := range tc.before {
					recordFull(t, sut, key, full)
				}
				time.Sleep(time.Until(tc.now))
				ctx := t.Context()

				// Act
				swapped, err := sut.CompareAndSwap(ctx, tc.key, tc.old, tc.next)
				full, _, loadErr := sut.Load(ctx, tc.lookup)

				// Assert
				if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
					t.Fatalf("MemoryBucketStore.CompareAndSwap(...) = %v, want %v", got, want)
				}
				if got, want := loadErr, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
					t.Fatalf("MemoryBucketStore.Load(%q) = %v, want %v", tc.lookup, got, want)
				}
				if got, want := swapped, tc.want; !cmp.Equal(got, want) {
					t.Errorf("MemoryBucketStore.CompareAndSwap(...) = %t, want %t", got, want)
				}
				if got, want := full, tc.wantFull; !cmp.Equal(got, want) {
					t.Errorf("MemoryBucketStore.Load(%q) = %v, want %v", tc.lookup, got, want)
				}
			})
		})
	}
}
