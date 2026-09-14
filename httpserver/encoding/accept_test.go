package encoding_test

import (
	"compress/flate"
	"compress/gzip"
	"maps"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/bitwizeshift/go-http-middleware/httpserver/encoding"
	"github.com/bitwizeshift/go-http-middleware/httpserver/encoding/encodingtest"
)

func TestSelectEncoding(t *testing.T) {
	t.Parallel()

	gz := encoding.Gzip(gzip.BestSpeed)
	df := encoding.Deflate(flate.BestSpeed)
	both := []encoding.Encoding{gz, df}

	testCases := []struct {
		name    string
		header  http.Header
		codings []encoding.Encoding
		want    encoding.Encoding
		wantOK  bool
	}{
		{
			name:    "NoHeader",
			header:  nil,
			codings: both,
			want:    encoding.Encoding{},
			wantOK:  false,
		},
		{
			name:    "EmptyHeader",
			header:  http.Header{"Accept-Encoding": {""}},
			codings: both,
			want:    encoding.Encoding{},
			wantOK:  false,
		},
		{
			name:    "Gzip",
			header:  http.Header{"Accept-Encoding": {"gzip"}},
			codings: both,
			want:    gz,
			wantOK:  true,
		},
		{
			name:    "Deflate",
			header:  http.Header{"Accept-Encoding": {"deflate"}},
			codings: both,
			want:    df,
			wantOK:  true,
		},
		{
			name:    "Uppercase",
			header:  http.Header{"Accept-Encoding": {"GZIP"}},
			codings: both,
			want:    gz,
			wantOK:  true,
		},
		{
			name:    "Whitespace",
			header:  http.Header{"Accept-Encoding": {" deflate ; q=0.5 , gzip "}},
			codings: both,
			want:    gz,
			wantOK:  true,
		},
		{
			name:    "HigherWeightWins",
			header:  http.Header{"Accept-Encoding": {"gzip;q=0.5, deflate"}},
			codings: both,
			want:    df,
			wantOK:  true,
		},
		{
			name:    "ZeroWeightRefuses",
			header:  http.Header{"Accept-Encoding": {"gzip;q=0"}},
			codings: both,
			want:    encoding.Encoding{},
			wantOK:  false,
		},
		{
			name:    "InvalidWeightIsOne",
			header:  http.Header{"Accept-Encoding": {"gzip;q=abc"}},
			codings: both,
			want:    gz,
			wantOK:  true,
		},
		{
			name:    "Wildcard",
			header:  http.Header{"Accept-Encoding": {"*"}},
			codings: both,
			want:    gz,
			wantOK:  true,
		},
		{
			name:    "WildcardSkipsNamed",
			header:  http.Header{"Accept-Encoding": {"*, gzip;q=0"}},
			codings: both,
			want:    df,
			wantOK:  true,
		},
		{
			name:    "TieTakesServerOrder",
			header:  http.Header{"Accept-Encoding": {"deflate, gzip"}},
			codings: both,
			want:    gz,
			wantOK:  true,
		},
		{
			name:    "Unknown",
			header:  http.Header{"Accept-Encoding": {"br"}},
			codings: both,
			want:    encoding.Encoding{},
			wantOK:  false,
		},
		{
			name:    "NilEncoder",
			header:  http.Header{"Accept-Encoding": {"gzip"}},
			codings: []encoding.Encoding{{Name: "gzip"}},
			want:    encoding.Encoding{},
			wantOK:  false,
		},
		{
			name:    "NoCodings",
			header:  http.Header{"Accept-Encoding": {"gzip"}},
			codings: nil,
			want:    encoding.Encoding{},
			wantOK:  false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			maps.Copy(req.Header, tc.header)

			// Act
			coding, ok := encoding.SelectEncoding(req, tc.codings...)

			// Assert
			if got, want := ok, tc.wantOK; !cmp.Equal(got, want) {
				t.Errorf("SelectEncoding(...) ok = %v, want %v", got, want)
			}
			if got, want := coding, tc.want; !cmp.Equal(got, want, encodingtest.CompareCodings()) {
				t.Errorf("SelectEncoding(...) = %v, want %v", got.Name, want.Name)
			}
		})
	}
}
