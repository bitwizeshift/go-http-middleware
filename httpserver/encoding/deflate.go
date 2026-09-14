package encoding

import (
	"compress/flate"
	"io"
)

// Deflate returns the deflate [Encoding] with the specified compression level.
// The level is a [flate] level, such as [flate.BestSpeed].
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
	return flate.NewWriter(w, e.level)
}

var _ ResponseEncoder = deflateEncoder{}

type deflateDecoder struct{}

func (deflateDecoder) DecodeRequest(r io.Reader) (io.ReadCloser, error) {
	return flate.NewReader(r), nil
}

var _ RequestDecoder = deflateDecoder{}
