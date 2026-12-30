// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package encoding

import (
	"compress/zlib"
	"io"
)

// Deflate returns the deflate [Encoding] with the specified compression level.
// The level is a [zlib] level, such as [zlib.BestSpeed].
func Deflate(level int) Encoding {
	return Encoding{
		Name:    "deflate",
		Encoder: deflateEncoder{level: level},
		Decoder: deflateDecoder{},
	}
}

type deflateEncoder struct {
	level int
}

func (e deflateEncoder) EncodeResponse(w io.Writer) (io.WriteCloser, error) {
	return zlib.NewWriterLevel(w, e.level)
}

var _ ResponseEncoder = deflateEncoder{}

type deflateDecoder struct{}

func (deflateDecoder) DecodeRequest(r io.Reader) (io.ReadCloser, error) {
	return zlib.NewReader(r)
}

var _ RequestDecoder = deflateDecoder{}
