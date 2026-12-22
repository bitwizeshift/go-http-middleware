package cachetest_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/bitwizeshift/go-http-middleware/httpserver/cache"
	"github.com/bitwizeshift/go-http-middleware/httpserver/cache/cachetest"
)

func TestErrCache_Get_ReturnsErr(t *testing.T) {
	t.Parallel()

	// Arrange
	testErr := errors.New("test error")
	sut := cachetest.ErrCache(testErr)
	ctx := context.Background()

	// Act
	value, err := sut.Get(ctx, "k")

	// Assert
	if got, want := err, testErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("ErrCache(...).Get(...) = %v, want %v", got, want)
	}
	if got, want := value, []byte(nil); !cmp.Equal(got, want) {
		t.Errorf("ErrCache(...).Get(...) = %q, want %q", got, want)
	}
}

func TestErrCache_Set_ReturnsErr(t *testing.T) {
	t.Parallel()

	// Arrange
	testErr := errors.New("test error")
	sut := cachetest.ErrCache(testErr)
	ctx := context.Background()

	// Act
	err := sut.Set(ctx, "k", []byte("v"), time.Minute)

	// Assert
	if got, want := err, testErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("ErrCache(...).Set(...) = %v, want %v", got, want)
	}
}

func TestSetErrCache_Get_ReturnsMiss(t *testing.T) {
	t.Parallel()

	// Arrange
	testErr := errors.New("test error")
	sut := cachetest.SetErrCache(testErr)
	ctx := context.Background()

	// Act
	value, err := sut.Get(ctx, "k")

	// Assert
	if got, want := err, cache.ErrCacheMiss; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("SetErrCache(...).Get(...) = %v, want %v", got, want)
	}
	if got, want := value, []byte(nil); !cmp.Equal(got, want) {
		t.Errorf("SetErrCache(...).Get(...) = %q, want %q", got, want)
	}
}

func TestSetErrCache_Set_ReturnsErr(t *testing.T) {
	t.Parallel()

	// Arrange
	testErr := errors.New("test error")
	sut := cachetest.SetErrCache(testErr)
	ctx := context.Background()

	// Act
	err := sut.Set(ctx, "k", []byte("v"), time.Minute)

	// Assert
	if got, want := err, testErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("SetErrCache(...).Set(...) = %v, want %v", got, want)
	}
}
