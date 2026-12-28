package fingerprint_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/bitwizeshift/go-http-middleware/httpserver/fingerprint"
	"github.com/bitwizeshift/go-http-middleware/httpserver/fingerprint/fingerprinttest"
)

func TestFingerprinterFunc_Fingerprint(t *testing.T) {
	t.Parallel()

	// Arrange
	sut := fingerprint.FingerprinterFunc(func(*http.Request) (string, error) {
		return "abc", nil
	})
	r := httptest.NewRequest(http.MethodGet, "/", nil)

	// Act
	got, err := sut.Fingerprint(r)

	// Assert
	if got, want := err, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("FingerprinterFunc.Fingerprint() error = %v, want %v", got, want)
	}
	if got, want := got, "abc"; !cmp.Equal(got, want) {
		t.Errorf("FingerprinterFunc.Fingerprint() = %q, want %q", got, want)
	}
}

// The digests below are the SHA-256 of each value followed by a NUL byte.
const (
	digestA    = "ffe9aaeaa2a2d5048174df0b80599ef0197ec024c4b051bc9860cff58ef7f9f3"
	digestABC  = "629c2f14f654f026086f2aefe1855533d0897f49df86a19073be17b237361b09"
	digestABC2 = "aa795aa4bbb6117911ef062e271bcb05ccfd58ea439da7d46a44e3a3fcefa790"
)

func TestSHA256(t *testing.T) {
	t.Parallel()

	testErr := errors.New("test error")
	testCases := []struct {
		name    string
		sources []fingerprint.Source
		want    string
		wantErr error
	}{
		{
			name:    "NoSources",
			sources: nil,
			want:    "",
			wantErr: fingerprint.ErrNoSource,
		},
		{
			name:    "SourceFails",
			sources: []fingerprint.Source{fingerprinttest.ErrSource(testErr)},
			want:    "",
			wantErr: testErr,
		},
		{
			name:    "OneSource",
			sources: []fingerprint.Source{fingerprinttest.FixedSource("a")},
			want:    digestA,
			wantErr: nil,
		},
		{
			name: "SplitAfterTwo",
			sources: []fingerprint.Source{
				fingerprinttest.FixedSource("ab"),
				fingerprinttest.FixedSource("c"),
			},
			want:    digestABC,
			wantErr: nil,
		},
		{
			name: "SplitAfterOne",
			sources: []fingerprint.Source{
				fingerprinttest.FixedSource("a"),
				fingerprinttest.FixedSource("bc"),
			},
			want:    digestABC2,
			wantErr: nil,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := fingerprint.SHA256(tc.sources...)
			r := httptest.NewRequest(http.MethodGet, "/", nil)

			// Act
			got, err := sut.Fingerprint(r)

			// Assert
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("SHA256().Fingerprint() error = %v, want %v", got, want)
			}
			if got, want := got, tc.want; !cmp.Equal(got, want) {
				t.Errorf("SHA256().Fingerprint() = %q, want %q", got, want)
			}
		})
	}
}
