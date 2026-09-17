package subnet_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/bitwizeshift/go-http-middleware/httpserver/subnet"
)

var errTest = errors.New("test error")

func TestResolveError_Unwrap(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		sut     *subnet.ResolveError
		wantErr error
	}{
		{
			name:    "MatchesSentinel",
			sut:     &subnet.ResolveError{Source: "remote addr"},
			wantErr: subnet.ErrUnresolved,
		}, {
			name:    "MatchesSentinelWithCause",
			sut:     &subnet.ResolveError{Source: "remote addr", Err: errTest},
			wantErr: subnet.ErrUnresolved,
		}, {
			name:    "MatchesCause",
			sut:     &subnet.ResolveError{Source: "remote addr", Err: errTest},
			wantErr: errTest,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := tc.sut

			// Act
			err := error(sut)

			// Assert
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("ResolveError.Unwrap(...) = %v, want %v", got, want)
			}
		})
	}
}

func TestResolveError_Error(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		sut  *subnet.ResolveError
		want string
	}{
		{
			name: "ReportsSource",
			sut:  &subnet.ResolveError{Source: "X-Forwarded-For", Value: "bogus", Err: errTest},
			want: "X-Forwarded-For",
		}, {
			name: "ReportsValue",
			sut:  &subnet.ResolveError{Source: "X-Forwarded-For", Value: "bogus", Err: errTest},
			want: `"bogus"`,
		}, {
			name: "ReportsCause",
			sut:  &subnet.ResolveError{Source: "X-Forwarded-For", Value: "bogus", Err: errTest},
			want: "test error",
		}, {
			name: "ReportsSentinel",
			sut:  &subnet.ResolveError{},
			want: "client address unresolved",
		}, {
			name: "ReportsValueWithSource",
			sut:  &subnet.ResolveError{Value: "bogus"},
			want: `"bogus"`,
		}, {
			name: "ReportsSourceWithoutValue",
			sut:  &subnet.ResolveError{Source: "remote addr"},
			want: "remote addr",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := tc.sut

			// Act
			msg := sut.Error()

			// Assert
			reported := strings.Contains(msg, tc.want)
			if got, want := reported, true; !cmp.Equal(got, want) {
				t.Errorf("ResolveError.Error(...) = %q, want substring %q", msg, tc.want)
			}
		})
	}
}
