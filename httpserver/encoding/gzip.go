// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package encoding

import (
	"compress/gzip"
	"io"
)

// Gzip returns the gzip [Encoding], with the specified compression level. The
// level is a [gzip] level, such as [gzip.BestSpeed].
func Gzip(level int) Encoding {
	return Encoding{
		Name:    "gzip",
		Encoder: gzipEncoder{level: level},
		Decoder: gzipDecoder{},
	}
}

type gzipEncoder struct {
	level int
}

func (e gzipEncoder) EncodeResponse(w io.Writer) (io.WriteCloser, error) {
	return gzip.NewWriterLevel(w, e.level)
}

var _ ResponseEncoder = gzipEncoder{}

type gzipDecoder struct{}

func (gzipDecoder) DecodeRequest(r io.Reader) (io.ReadCloser, error) {
	return gzip.NewReader(r)
}

var _ RequestDecoder = gzipDecoder{}
