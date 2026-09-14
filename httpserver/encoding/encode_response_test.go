package encoding_test

import (
	"bytes"
	"compress/flate"
	"compress/gzip"
	"errors"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/bitwizeshift/go-http-middleware/httpserver/encoding"
	"github.com/bitwizeshift/go-http-middleware/httpserver/encoding/encodingtest"
	"github.com/bitwizeshift/go-http-middleware/httpserver/httpservertest"
)

func TestEncodeResponse(t *testing.T) {
	t.Parallel()

	gz := encoding.Gzip(gzip.BestSpeed)
	df := encoding.Deflate(flate.BestSpeed)
	both := []encoding.Encoding{gz, df}
	testErr := errors.New("test error")

	const plain = "hello, world"
	const textPlain = "text/plain; charset=utf-8"
	acceptGzip := http.Header{"Accept-Encoding": {"gzip"}}
	acceptDeflate := http.Header{"Accept-Encoding": {"deflate"}}

	testCases := []struct {
		name       string
		codings    []encoding.Encoding
		header     http.Header
		handler    http.Handler
		wantStatus int
		wantHeader http.Header
		wantBody   string
	}{
		{
			name:       "NotAccepted",
			codings:    both,
			header:     nil,
			handler:    httpservertest.BodyHandler(plain),
			wantStatus: http.StatusOK,
			wantHeader: http.Header{
				"Vary":         {"Accept-Encoding"},
				"Content-Type": {textPlain},
			},
			wantBody: plain,
		},
		{
			name:       "Gzip",
			codings:    both,
			header:     acceptGzip,
			handler:    httpservertest.BodyHandler(plain),
			wantStatus: http.StatusOK,
			wantHeader: http.Header{
				"Vary":             {"Accept-Encoding"},
				"Content-Encoding": {"gzip"},
				"Content-Type":     {textPlain},
			},
			wantBody: encodingtest.Encode(t, gz.Encoder, plain),
		},
		{
			name:       "Deflate",
			codings:    both,
			header:     acceptDeflate,
			handler:    httpservertest.BodyHandler(plain),
			wantStatus: http.StatusOK,
			wantHeader: http.Header{
				"Vary":             {"Accept-Encoding"},
				"Content-Encoding": {"deflate"},
				"Content-Type":     {textPlain},
			},
			wantBody: encodingtest.Encode(t, df.Encoder, plain),
		},
		{
			name:    "ContentTypeKept",
			codings: both,
			header:  acceptGzip,
			handler: httpservertest.HeaderHandler(
				http.Header{"Content-Type": {"application/json"}}, `{}`,
			),
			wantStatus: http.StatusOK,
			wantHeader: http.Header{
				"Vary":             {"Accept-Encoding"},
				"Content-Encoding": {"gzip"},
				"Content-Type":     {"application/json"},
			},
			wantBody: encodingtest.Encode(t, gz.Encoder, `{}`),
		},
		{
			name:    "ContentLengthRemoved",
			codings: both,
			header:  acceptGzip,
			handler: httpservertest.HeaderHandler(
				http.Header{"Content-Length": {"12"}}, plain,
			),
			wantStatus: http.StatusOK,
			wantHeader: http.Header{
				"Vary":             {"Accept-Encoding"},
				"Content-Encoding": {"gzip"},
				"Content-Type":     {textPlain},
			},
			wantBody: encodingtest.Encode(t, gz.Encoder, plain),
		},
		{
			name:    "HandlerEncoded",
			codings: both,
			header:  acceptGzip,
			handler: httpservertest.HeaderHandler(
				http.Header{"Content-Encoding": {"br"}}, plain,
			),
			wantStatus: http.StatusOK,
			wantHeader: http.Header{
				"Vary":             {"Accept-Encoding"},
				"Content-Encoding": {"br"},
				"Content-Type":     {textPlain},
			},
			wantBody: plain,
		},
		{
			name:       "NoContent",
			codings:    both,
			header:     acceptGzip,
			handler:    httpservertest.StatusHandler(http.StatusNoContent),
			wantStatus: http.StatusNoContent,
			wantHeader: http.Header{"Vary": {"Accept-Encoding"}},
			wantBody:   "",
		},
		{
			name:       "NotModified",
			codings:    both,
			header:     acceptGzip,
			handler:    httpservertest.StatusHandler(http.StatusNotModified),
			wantStatus: http.StatusNotModified,
			wantHeader: http.Header{"Vary": {"Accept-Encoding"}},
			wantBody:   "",
		},
		{
			name:       "StatusWithoutBody",
			codings:    both,
			header:     acceptGzip,
			handler:    httpservertest.StatusHandler(http.StatusOK),
			wantStatus: http.StatusOK,
			wantHeader: http.Header{"Vary": {"Accept-Encoding"}},
			wantBody:   "",
		},
		{
			name:       "NoWrite",
			codings:    both,
			header:     acceptGzip,
			handler:    httpservertest.NoOpHandler(),
			wantStatus: http.StatusOK,
			wantHeader: http.Header{"Vary": {"Accept-Encoding"}},
			wantBody:   "",
		},
		{
			name:       "Flushed",
			codings:    both,
			header:     acceptGzip,
			handler:    httpservertest.FlushHandler(plain),
			wantStatus: http.StatusOK,
			wantHeader: http.Header{
				"Vary":             {"Accept-Encoding"},
				"Content-Encoding": {"gzip"},
				"Content-Type":     {textPlain},
			},
			wantBody: flushed(t, gz.Encoder, plain),
		},
		{
			name:       "FlushedThroughFlusher",
			codings:    both,
			header:     acceptGzip,
			handler:    &flusherHandler{body: plain},
			wantStatus: http.StatusOK,
			wantHeader: http.Header{
				"Vary":             {"Accept-Encoding"},
				"Content-Encoding": {"gzip"},
				"Content-Type":     {textPlain},
			},
			wantBody: flushed(t, gz.Encoder, plain),
		},
		{
			name:       "Streamed",
			codings:    both,
			header:     acceptGzip,
			handler:    &streamHandler{chunks: []string{"one", "two"}},
			wantStatus: http.StatusOK,
			wantHeader: http.Header{
				"Vary":             {"Accept-Encoding"},
				"Content-Encoding": {"gzip"},
			},
			wantBody: streamed(t, gz.Encoder, "one", "two"),
		},
		{
			name:       "EncoderError",
			codings:    []encoding.Encoding{encodingtest.ErrCoding("gzip", testErr)},
			header:     acceptGzip,
			handler:    httpservertest.BodyHandler(plain),
			wantStatus: http.StatusOK,
			wantHeader: http.Header{
				"Vary":         {"Accept-Encoding"},
				"Content-Type": {textPlain},
			},
			wantBody: plain,
		},
		{
			name:       "EncoderErrorFlushed",
			codings:    []encoding.Encoding{encodingtest.ErrCoding("gzip", testErr)},
			header:     acceptGzip,
			handler:    httpservertest.FlushHandler(plain),
			wantStatus: http.StatusOK,
			wantHeader: http.Header{
				"Vary":         {"Accept-Encoding"},
				"Content-Type": {textPlain},
			},
			wantBody: plain,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := encoding.EncodeResponse(tc.codings...)
			handler := sut.Chain(tc.handler)
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			maps.Copy(req.Header, tc.header)
			rec := httptest.NewRecorder()

			// Act
			handler.ServeHTTP(rec, req)
			resp := rec.Result()
			body := rec.Body.String()

			// Assert
			if got, want := resp.StatusCode, tc.wantStatus; !cmp.Equal(got, want) {
				t.Errorf("EncodeResponse(...) status = %v, want %v", got, want)
			}
			if got, want := resp.Header, tc.wantHeader; !cmp.Equal(got, want) {
				t.Errorf("EncodeResponse(...) header (-want +got):\n%s", cmp.Diff(want, got))
			}
			if got, want := body, tc.wantBody; !cmp.Equal(got, want) {
				t.Errorf("EncodeResponse(...) body = %q, want %q", got, want)
			}
		})
	}
}

// flusherHandler writes body, then flushes through a [net/http.Flusher]
// assertion on the writer, as code from before [net/http.ResponseController]
// does.
type flusherHandler struct {
	body string
}

func (fh *flusherHandler) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	_, _ = w.Write([]byte(fh.body))

	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
}

var _ http.Handler = (*flusherHandler)(nil)

// streamHandler flushes the header before it writes, then writes each chunk
// and flushes after it, as a handler that streams does.
type streamHandler struct {
	chunks []string
}

func (sh *streamHandler) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	rc := http.NewResponseController(w)
	_ = rc.Flush()

	for _, chunk := range sh.chunks {
		_, _ = w.Write([]byte(chunk))
		_ = rc.Flush()
	}
}

var _ http.Handler = (*streamHandler)(nil)

// flushed returns body encoded with encoder, with a flush after the body and
// before the close, which is what a handler that flushes produces.
func flushed(t *testing.T, encoder encoding.ResponseEncoder, body string) string {
	t.Helper()

	var buf bytes.Buffer
	w := newFlushWriter(t, encoder, &buf)
	w.write(body)
	w.flush()
	w.close()
	return buf.String()
}

// streamed returns chunks encoded with encoder, with a flush before the first
// chunk and after each chunk, which is what a handler that streams produces.
func streamed(t *testing.T, encoder encoding.ResponseEncoder, chunks ...string) string {
	t.Helper()

	var buf bytes.Buffer
	w := newFlushWriter(t, encoder, &buf)
	w.flush()
	for _, chunk := range chunks {
		w.write(chunk)
		w.flush()
	}
	w.close()
	return buf.String()
}

// flushWriter drives an encoder and fails the test on any error.
type flushWriter struct {
	t *testing.T
	w io.WriteCloser
}

func newFlushWriter(t *testing.T, encoder encoding.ResponseEncoder, buf io.Writer) *flushWriter {
	t.Helper()

	w, err := encoder.EncodeResponse(buf)
	if err != nil {
		t.Fatalf("NewWriter: %v", err)
	}
	return &flushWriter{t: t, w: w}
}

func (fw *flushWriter) write(s string) {
	fw.t.Helper()

	if _, err := io.WriteString(fw.w, s); err != nil {
		fw.t.Fatalf("Write: %v", err)
	}
}

func (fw *flushWriter) flush() {
	fw.t.Helper()

	if err := fw.w.(interface{ Flush() error }).Flush(); err != nil {
		fw.t.Fatalf("Flush: %v", err)
	}
}

func (fw *flushWriter) close() {
	fw.t.Helper()

	if err := fw.w.Close(); err != nil {
		fw.t.Fatalf("Close: %v", err)
	}
}
