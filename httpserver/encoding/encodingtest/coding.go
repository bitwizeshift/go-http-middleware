// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package encodingtest

import (
	"io"

	"github.com/bitwizeshift/go-http-middleware/httpserver/encoding"
)

// ErrEncoder returns a [encoding.ResponseEncoder] that returns err from NewWriter.
func ErrEncoder(err error) encoding.ResponseEncoder {
	return errEncoder{err: err}
}

type errEncoder struct {
	err error
}

func (e errEncoder) EncodeResponse(io.Writer) (io.WriteCloser, error) {
	return nil, e.err
}

var _ encoding.ResponseEncoder = errEncoder{}

// ErrDecoder returns a [encoding.RequestDecoder] that returns err from NewReader.
func ErrDecoder(err error) encoding.RequestDecoder {
	return errDecoder{err: err}
}

type errDecoder struct {
	err error
}

func (d errDecoder) DecodeRequest(io.Reader) (io.ReadCloser, error) {
	return nil, d.err
}

var _ encoding.RequestDecoder = errDecoder{}

// ErrCoding returns a [encoding.Encoding] with name whose encoder and decoder
// both return err.
func ErrCoding(name string, err error) encoding.Encoding {
	return encoding.Encoding{
		Name:    name,
		Encoder: ErrEncoder(err),
		Decoder: ErrDecoder(err),
	}
}
