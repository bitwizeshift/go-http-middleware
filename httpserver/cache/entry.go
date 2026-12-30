// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package cache

import (
	"bytes"
	"encoding/gob"
	"maps"
	"net/http"
)

// entry is the response that a [Cache] holds per key.
type entry struct {
	Status int
	Header http.Header
	Body   []byte
}

// encode returns e as the bytes that decode reads.
func (e entry) encode() ([]byte, error) {
	var buf bytes.Buffer
	if err := gob.NewEncoder(&buf).Encode(e); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// decode returns the entry that b holds, or an error if b is not the output
// of encode.
func decode(b []byte) (entry, error) {
	var e entry
	if err := gob.NewDecoder(bytes.NewReader(b)).Decode(&e); err != nil {
		return entry{}, err
	}
	return e, nil
}

// write sends e as the response of w.
func (e entry) write(w http.ResponseWriter) {
	maps.Copy(w.Header(), e.Header)
	w.WriteHeader(e.Status)

	_, _ = w.Write(e.Body)
}
