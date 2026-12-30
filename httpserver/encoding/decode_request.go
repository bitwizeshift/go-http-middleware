// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package encoding

import (
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"

	"github.com/bitwizeshift/go-http-middleware/httpserver"
)

// DecodeRequest returns a [httpserver.Middleware] that decodes the
// request body with the codings the request names in Content-Encoding.
//
// It sends [net/http.StatusUnsupportedMediaType] when the request names a
// coding that is not in codings, and does not forward the call to the next
// middleware handler.
//
// It otherwise replaces the body with a reader that decodes it, removes
// Content-Encoding and Content-Length from the request, and sets the request
// length to unknown.
func DecodeRequest(codings ...Encoding) httpserver.Middleware {
	decoders := newDecoders(codings)
	return httpserver.MiddlewareFunc(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			names := parseContentEncoding(r.Header.Get(headerContentEncoding))
			if len(names) == 0 {
				next.ServeHTTP(w, r)
				return
			}

			layers, ok := decoders.lookup(names)
			if !ok {
				respond(w, http.StatusUnsupportedMediaType)
				return
			}
			// this middleware strips the original content length from the request
			// headers; so we store the original length in the context so that callers
			// can still retrieve this later (if it's necessary).
			ctx := r.Context()
			ctx = withOriginalContentLength(ctx, r.ContentLength)
			r = r.WithContext(ctx)

			r.Body = decodeBody(r.Body, layers)
			r.Header.Del(headerContentEncoding)
			r.Header.Del(headerContentLength)
			r.ContentLength = -1

			next.ServeHTTP(w, r)
		})
	})
}

// parseContentEncoding returns the coding tokens of a Content-Encoding value,
// lowercase and in the order the client applied them. It drops identity.
func parseContentEncoding(value string) []string {
	var names []string
	for member := range strings.SplitSeq(value, ",") {
		name := strings.ToLower(strings.TrimSpace(member))
		if name == "" || name == tokenIdentity {
			continue
		}
		names = append(names, name)
	}
	return names
}

// decoders indexes the decoder of each coding by its lowercase name.
type decoders map[string]RequestDecoder

// newDecoders indexes each coding in codings that has a decoder. The first
// coding with a name wins.
func newDecoders(codings []Encoding) decoders {
	ds := decoders{}
	for _, coding := range codings {
		name := strings.ToLower(coding.Name)
		if _, ok := ds[name]; ok || coding.Decoder == nil {
			continue
		}
		ds[name] = coding.Decoder
	}
	return ds
}

// lookup returns the decoder of each name, in the same order. It reports false
// when any name has no decoder.
func (ds decoders) lookup(names []string) ([]RequestDecoder, bool) {
	layers := make([]RequestDecoder, 0, len(names))
	for _, name := range names {
		decoder, ok := ds[name]
		if !ok {
			return nil, false
		}
		layers = append(layers, decoder)
	}
	return layers, true
}

// decodeBody wraps body with each layer. The client applied the codings in
// order, so the last layer decodes first.
func decodeBody(body io.ReadCloser, layers []RequestDecoder) io.ReadCloser {
	for _, decoder := range slices.Backward(layers) {
		body = newReader(body, decoder)
	}
	return body
}

// reader decodes a body with a decoder that it opens on the first Read.
type reader struct {
	body    io.ReadCloser
	decoder RequestDecoder
	decoded io.ReadCloser
	err     error
}

func newReader(body io.ReadCloser, decoder RequestDecoder) *reader {
	return &reader{body: body, decoder: decoder}
}

// Read opens the decoder once, then reads decoded bytes. An error from the
// decoder on open returns from this and each later Read.
func (r *reader) Read(p []byte) (int, error) {
	r.open()
	if r.err != nil {
		return 0, r.err
	}
	return r.decoded.Read(p)
}

// Close closes the decoder when it is open, then closes the body.
func (r *reader) Close() error {
	if r.decoded == nil {
		return r.body.Close()
	}
	return errors.Join(r.decoded.Close(), r.body.Close())
}

// open opens the decoder once, and does nothing on each later call. It keeps
// decoded nil on an error, because a decoder can return a typed nil with it.
func (r *reader) open() {
	if r.decoded != nil || r.err != nil {
		return
	}
	decoded, err := r.decoder.DecodeRequest(r.body)
	if err != nil {
		r.err = err
		return
	}
	r.decoded = decoded
}

var _ io.ReadCloser = (*reader)(nil)

// respond sends status with the status text alone as the body.
func respond(w http.ResponseWriter, status int) {
	http.Error(w, http.StatusText(status), status)
}
