package rate_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/bitwizeshift/go-http-middleware/httpserver/limit/rate"
	"github.com/bitwizeshift/go-http-middleware/httpserver/limit/rate/ratetest"
)

// headerNow is the instant that every header writer test observes.
var headerNow = time.Unix(100, 0)

// headerDecision returns a [rate.Decision] that permits ten uses per minute,
// with remaining uses left, and that resets at reset.
func headerDecision(remaining int64, reset time.Time) rate.Decision {
	return rate.Decision{
		Allowed:   remaining > 0,
		Limit:     10,
		Remaining: remaining,
		Reset:     reset,
		Window:    time.Minute,
	}
}

// fields returns an [http.Header] that holds each name and value pair of
// pairs, in canonical form.
func fields(pairs ...string) http.Header {
	h := make(http.Header, len(pairs)/2)
	for i := 0; i+1 < len(pairs); i += 2 {
		h.Add(pairs[i], pairs[i+1])
	}
	return h
}

func TestDraftHeaders(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		policy   string
		header   http.Header
		decision rate.Decision
		want     http.Header
	}{
		{
			name:     "DefaultName",
			policy:   "",
			header:   http.Header{},
			decision: headerDecision(7, headerNow.Add(30*time.Second)),
			want: fields(
				"RateLimit-Policy", `"default";q=10;w=60`,
				"RateLimit", `"default";r=7;t=30`,
			),
		},
		{
			name:     "CustomName",
			policy:   "burst",
			header:   http.Header{},
			decision: headerDecision(7, headerNow.Add(30*time.Second)),
			want: fields(
				"RateLimit-Policy", `"burst";q=10;w=60`,
				"RateLimit", `"burst";r=7;t=30`,
			),
		},
		{
			name:     "EscapedName",
			policy:   `a"b\c`,
			header:   http.Header{},
			decision: headerDecision(7, headerNow.Add(30*time.Second)),
			want: fields(
				"RateLimit-Policy", `"a\"b\\c";q=10;w=60`,
				"RateLimit", `"a\"b\\c";r=7;t=30`,
			),
		},
		{
			name:     "RetryRoundsUp",
			policy:   "",
			header:   http.Header{},
			decision: headerDecision(0, headerNow.Add(1500*time.Millisecond)),
			want: fields(
				"RateLimit-Policy", `"default";q=10;w=60`,
				"RateLimit", `"default";r=0;t=2`,
			),
		},
		{
			name:     "ResetPassed",
			policy:   "",
			header:   http.Header{},
			decision: headerDecision(10, headerNow.Add(-10*time.Second)),
			want: fields(
				"RateLimit-Policy", `"default";q=10;w=60`,
				"RateLimit", `"default";r=10;t=0`,
			),
		},
		{
			name:     "AddsToExistingItems",
			policy:   "user",
			header:   fields("RateLimit-Policy", `"addr";q=100;w=60`, "RateLimit", `"addr";r=99;t=30`),
			decision: headerDecision(7, headerNow.Add(30*time.Second)),
			want: fields(
				"RateLimit-Policy", `"addr";q=100;w=60`,
				"RateLimit-Policy", `"user";q=10;w=60`,
				"RateLimit", `"addr";r=99;t=30`,
				"RateLimit", `"user";r=7;t=30`,
			),
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := rate.DraftHeaders(tc.policy)
			header := tc.header.Clone()

			// Act
			sut.Write(header, tc.decision, headerNow)

			// Assert
			if got, want := header, tc.want; !cmp.Equal(got, want) {
				t.Errorf("DraftHeaders.Write(...) = diff (-want +got):\n%s", cmp.Diff(want, got))
			}
		})
	}
}

func TestGitHubHeaders(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		header   http.Header
		decision rate.Decision
		want     http.Header
	}{
		{
			name:     "WholeSecond",
			header:   http.Header{},
			decision: headerDecision(7, headerNow.Add(30*time.Second)),
			want: fields(
				"X-RateLimit-Limit", "10",
				"X-RateLimit-Remaining", "7",
				"X-RateLimit-Reset", "130",
			),
		},
		{
			name:     "ResetRoundsUp",
			header:   http.Header{},
			decision: headerDecision(0, headerNow.Add(1500*time.Millisecond)),
			want: fields(
				"X-RateLimit-Limit", "10",
				"X-RateLimit-Remaining", "0",
				"X-RateLimit-Reset", "102",
			),
		},
		{
			name: "ReplacesExistingFields",
			header: fields(
				"X-RateLimit-Limit", "100",
				"X-RateLimit-Remaining", "99",
				"X-RateLimit-Reset", "900",
			),
			decision: headerDecision(7, headerNow.Add(30*time.Second)),
			want: fields(
				"X-RateLimit-Limit", "10",
				"X-RateLimit-Remaining", "7",
				"X-RateLimit-Reset", "130",
			),
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := rate.GitHubHeaders()
			header := tc.header.Clone()

			// Act
			sut.Write(header, tc.decision, headerNow)

			// Assert
			if got, want := header, tc.want; !cmp.Equal(got, want) {
				t.Errorf("GitHubHeaders.Write(...) = diff (-want +got):\n%s", cmp.Diff(want, got))
			}
		})
	}
}

func TestCompoundHeaderWriter(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		headers []rate.Headers
		want    http.Header
	}{
		{
			name:    "Empty",
			headers: nil,
			want:    http.Header{},
		},
		{
			name: "EachWriterInOrder",
			headers: []rate.Headers{
				ratetest.FixedHeaderWriter(fields("X-First", "1", "X-Shared", "first")),
				ratetest.FixedHeaderWriter(fields("X-Second", "2", "X-Shared", "second")),
			},
			want: fields("X-First", "1", "X-Second", "2", "X-Shared", "second"),
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := rate.ConcatHeaders(tc.headers...)
			header := http.Header{}

			// Act
			sut.Write(header, rate.Decision{}, headerNow)

			// Assert
			if got, want := header, tc.want; !cmp.Equal(got, want) {
				t.Errorf("CompoundHeaderWriter.WriteHeader(...) = diff (-want +got):\n%s", cmp.Diff(want, got))
			}
		})
	}
}
