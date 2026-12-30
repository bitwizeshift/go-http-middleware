// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package encoding

import "io"

// ResponseEncoder adapts an [http.Response]'s writer stream to encode the
// response object into a new and different format.
//
// This may be used for things like stream-compression or other forms of
// transformation responses.
type ResponseEncoder interface {
	// EncodeResponse returns a writer that encodes what it receives into w.
	EncodeResponse(w io.Writer) (io.WriteCloser, error)
}

// RequestDecoder adapts an [http.Request]'s Body stream to decode the
// request object from a new and different format.
//
// This may be used for things like stream-decompression or other forms of
// transformation of request bodies.
type RequestDecoder interface {
	// DecodeRequest returns a reader that decodes r, or an error.
	DecodeRequest(r io.Reader) (io.ReadCloser, error)
}

// Encoding is one content coding, as named in Content-Encoding and
// Accept-Encoding.
type Encoding struct {
	// Name is the coding token, such as "gzip". The comparison with a request
	// header is case-insensitive.
	Name string

	// Encoder compresses a response in this coding. A nil Encoder means the
	// server does not send this coding.
	Encoder ResponseEncoder

	// Decoder decompresses a request in this coding. A nil Decoder means the
	// server does not accept this coding.
	Decoder RequestDecoder
}
