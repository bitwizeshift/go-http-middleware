package encoding_test

import (
	"compress/flate"
	"compress/gzip"
	"errors"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/bitwizeshift/go-http-middleware/httpserver/encoding"
	"github.com/bitwizeshift/go-http-middleware/httpserver/encoding/encodingtest"
)

func TestDecodeRequest(t *testing.T) {
	t.Parallel()

	gz := encoding.Gzip(gzip.BestSpeed)
	df := encoding.Deflate(flate.BestSpeed)
	both := []encoding.Encoding{gz, df}
	testErr := errors.New("test error")

	const contentType = "application/x-tar"
	const plain = "hello, world"
	large := strings.Repeat(plain, 1000)
	gzipped := encodingtest.Encode(t, gz.Encoder, plain)
	deflated := encodingtest.Encode(t, df.Encoder, plain)
	layered := encodingtest.Encode(t, df.Encoder, gzipped)
	largeGzipped := encodingtest.Encode(t, gz.Encoder, large)

	testCases := []struct {
		name         string
		codings      []encoding.Encoding
		header       http.Header
		body         string
		wantStatus   int
		wantBody     string
		wantRequests []request
	}{
		{
			name:         "NoContentEncoding",
			codings:      both,
			header:       http.Header{"Content-Type": {contentType}},
			body:         plain,
			wantStatus:   http.StatusOK,
			wantBody:     "",
			wantRequests: []request{forwarded(contentType, plain)},
		},
		{
			name:         "Identity",
			codings:      both,
			header:       http.Header{"Content-Encoding": {"identity"}},
			body:         plain,
			wantStatus:   http.StatusOK,
			wantBody:     "",
			wantRequests: []request{identity(plain)},
		},
		{
			name:         "Gzip",
			codings:      both,
			header:       encoded("gzip", contentType, gzipped),
			body:         gzipped,
			wantStatus:   http.StatusOK,
			wantBody:     "",
			wantRequests: []request{decoded(contentType, plain)},
		},
		{
			name:         "Deflate",
			codings:      both,
			header:       encoded("deflate", contentType, deflated),
			body:         deflated,
			wantStatus:   http.StatusOK,
			wantBody:     "",
			wantRequests: []request{decoded(contentType, plain)},
		},
		{
			name:         "Uppercase",
			codings:      both,
			header:       encoded("GZIP", contentType, gzipped),
			body:         gzipped,
			wantStatus:   http.StatusOK,
			wantBody:     "",
			wantRequests: []request{decoded(contentType, plain)},
		},
		{
			name:         "LayeredInOrder",
			codings:      both,
			header:       encoded("gzip, deflate", contentType, layered),
			body:         layered,
			wantStatus:   http.StatusOK,
			wantBody:     "",
			wantRequests: []request{decoded(contentType, plain)},
		},
		{
			name:         "LargeBody",
			codings:      both,
			header:       encoded("gzip", contentType, largeGzipped),
			body:         largeGzipped,
			wantStatus:   http.StatusOK,
			wantBody:     "",
			wantRequests: []request{decoded(contentType, large)},
		},
		{
			name:         "Unknown",
			codings:      both,
			header:       encoded("br", contentType, plain),
			body:         plain,
			wantStatus:   http.StatusUnsupportedMediaType,
			wantBody:     http.StatusText(http.StatusUnsupportedMediaType) + "\n",
			wantRequests: nil,
		},
		{
			name:         "UnknownAmongKnown",
			codings:      both,
			header:       encoded("gzip, br", contentType, gzipped),
			body:         gzipped,
			wantStatus:   http.StatusUnsupportedMediaType,
			wantBody:     http.StatusText(http.StatusUnsupportedMediaType) + "\n",
			wantRequests: nil,
		},
		{
			name:         "NilDecoder",
			codings:      []encoding.Encoding{{Name: "gzip", Encoder: gz.Encoder}},
			header:       encoded("gzip", contentType, gzipped),
			body:         gzipped,
			wantStatus:   http.StatusUnsupportedMediaType,
			wantBody:     http.StatusText(http.StatusUnsupportedMediaType) + "\n",
			wantRequests: nil,
		},
		{
			name:         "NoCodings",
			codings:      nil,
			header:       encoded("gzip", contentType, gzipped),
			body:         gzipped,
			wantStatus:   http.StatusUnsupportedMediaType,
			wantBody:     http.StatusText(http.StatusUnsupportedMediaType) + "\n",
			wantRequests: nil,
		},
		{
			name:         "CorruptBody",
			codings:      both,
			header:       encoded("gzip", contentType, plain),
			body:         plain,
			wantStatus:   http.StatusOK,
			wantBody:     "",
			wantRequests: []request{failed(contentType, gzip.ErrHeader)},
		},
		{
			name:         "DecoderError",
			codings:      []encoding.Encoding{encodingtest.ErrCoding("gzip", testErr)},
			header:       encoded("gzip", contentType, gzipped),
			body:         gzipped,
			wantStatus:   http.StatusOK,
			wantBody:     "",
			wantRequests: []request{failed(contentType, testErr)},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := encoding.DecodeRequest(tc.codings...)
			spy := &spyHandler{}
			handler := sut.Chain(spy)
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tc.body))
			maps.Copy(req.Header, tc.header)
			rec := httptest.NewRecorder()

			// Act
			handler.ServeHTTP(rec, req)
			body := rec.Body.String()

			// Assert
			if got, want := rec.Code, tc.wantStatus; !cmp.Equal(got, want) {
				t.Errorf("DecodeRequest(...) status = %v, want %v", got, want)
			}
			if got, want := body, tc.wantBody; !cmp.Equal(got, want) {
				t.Errorf("DecodeRequest(...) body = %q, want %q", got, want)
			}
			opts := cmp.Options{cmpopts.EquateErrors(), cmpopts.EquateEmpty()}
			if got, want := spy.Requests, tc.wantRequests; !cmp.Equal(got, want, opts) {
				t.Errorf("DecodeRequest(...) requests (-want +got):\n%s", cmp.Diff(want, got, opts))
			}
		})
	}
}

// request is what a [spyHandler] records of one request: the header, the
// declared length, the body it read, and the error the body returned from a
// read or from its close.
type request struct {
	Header        http.Header
	ContentLength int64
	Body          string
	Err           error
}

// spyHandler is an [net/http.Handler] that reads and closes the body of each
// request it serves, records the request, and writes nothing.
type spyHandler struct {
	Requests []request
}

func (sh *spyHandler) ServeHTTP(_ http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	sh.Requests = append(sh.Requests, request{
		Header:        r.Header.Clone(),
		ContentLength: r.ContentLength,
		Body:          string(body),
		Err:           errors.Join(err, r.Body.Close()),
	})
}

var _ http.Handler = (*spyHandler)(nil)

// encoded returns the header of a request that carries body in coding, with
// the content type of the decoded payload.
func encoded(coding, contentType, body string) http.Header {
	return http.Header{
		"Content-Encoding": {coding},
		"Content-Length":   {strconv.Itoa(len(body))},
		"Content-Type":     {contentType},
	}
}

// forwarded returns the record of a request without a coding that the
// middleware forwards as it is.
func forwarded(contentType, body string) request {
	return request{
		Header:        http.Header{"Content-Type": {contentType}},
		ContentLength: int64(len(body)),
		Body:          body,
	}
}

// identity returns the record of a request in the identity coding that the
// middleware forwards as it is.
func identity(body string) request {
	return request{
		Header:        http.Header{"Content-Encoding": {"identity"}},
		ContentLength: int64(len(body)),
		Body:          body,
	}
}

// decoded returns the record of a request whose body the middleware decoded
// to body.
func decoded(contentType, body string) request {
	return request{
		Header:        http.Header{"Content-Type": {contentType}},
		ContentLength: -1,
		Body:          body,
	}
}

// failed returns the record of a request whose decoded body returned err.
func failed(contentType string, err error) request {
	return request{
		Header:        http.Header{"Content-Type": {contentType}},
		ContentLength: -1,
		Err:           err,
	}
}
