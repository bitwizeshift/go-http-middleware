package fingerprint_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/bitwizeshift/go-http-middleware/httpserver/fingerprint"
	"github.com/bitwizeshift/go-http-middleware/httpserver/fingerprint/fingerprinttest"
)

// presentHeader is the response field that reportHandler sets to whether the
// request context carried a fingerprint.
const presentHeader = "Fingerprint-Present"

// reportHandler returns an [http.Handler] that writes the fingerprint carried
// by the request context as the body, and reports whether one was present in
// the presentHeader field.
func reportHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fp, ok := fingerprint.FingerprintFrom(r.Context())
		w.Header().Set(presentHeader, strconv.FormatBool(ok))
		_, _ = w.Write([]byte(fp))
	})
}

func TestIdentify(t *testing.T) {
	t.Parallel()

	testErr := errors.New("test error")
	testCases := []struct {
		name          string
		fingerprinter fingerprint.Fingerprinter
		policy        fingerprint.ErrorPolicy
		want          string
		wantPresent   string
	}{
		{
			name:          "Identified",
			fingerprinter: fingerprinttest.FixedFingerprinter("abc"),
			want:          "abc",
			wantPresent:   "true",
		},
		{
			name:          "Unidentified",
			fingerprinter: fingerprinttest.ErrFingerprinter(testErr),
			want:          "",
			wantPresent:   "false",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := fingerprint.Identify(tc.fingerprinter, tc.policy).Chain(reportHandler())
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			w := httptest.NewRecorder()

			// Act
			sut.ServeHTTP(w, r)
			body := w.Body.String()
			present := w.Header().Get(presentHeader)

			// Assert
			if got, want := present, tc.wantPresent; !cmp.Equal(got, want) {
				t.Errorf("Identify() present = %q, want %q", got, want)
			}
			if got, want := body, tc.want; !cmp.Equal(got, want) {
				t.Errorf("Identify() body = %q, want %q", got, want)
			}
		})
	}
}
