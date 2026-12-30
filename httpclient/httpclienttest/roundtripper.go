// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package httpclienttest

import (
	"net/http"
	"sync"
)

// roundTripperFunc adapts a function into an [http.RoundTripper].
type roundTripperFunc func(r *http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

var _ http.RoundTripper = roundTripperFunc(nil)

// EchoRoundTripper returns an [http.RoundTripper] that responds with
// [http.StatusOK], a clone of the request header, and the request body. The
// Request field of the response is the request it received.
//
// A request without a body gets [http.NoBody] as the response body.
func EchoRoundTripper() http.RoundTripper {
	return roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		body := r.Body
		if body == nil {
			body = http.NoBody
		}
		return &http.Response{
			StatusCode:    http.StatusOK,
			Status:        http.StatusText(http.StatusOK),
			Header:        r.Header.Clone(),
			Body:          body,
			ContentLength: r.ContentLength,
			Request:       r,
		}, nil
	})
}

// FixedRoundTripper returns an [http.RoundTripper] that responds with resp as
// given.
func FixedRoundTripper(resp *http.Response) http.RoundTripper {
	return roundTripperFunc(func(*http.Request) (*http.Response, error) {
		return resp, nil
	})
}

// SequenceRoundTripper returns an [http.RoundTripper] that sends the n-th
// call to the n-th transport in transports. The last transport handles every
// later call. It panics when transports is empty.
func SequenceRoundTripper(transports ...http.RoundTripper) http.RoundTripper {
	if len(transports) == 0 {
		panic("httpclienttest.SequenceRoundTripper: no transports")
	}
	return &sequenceRoundTripper{transports: transports}
}

type sequenceRoundTripper struct {
	mu         sync.Mutex
	transports []http.RoundTripper
	calls      int
}

func (s *sequenceRoundTripper) RoundTrip(r *http.Request) (*http.Response, error) {
	s.mu.Lock()
	transport := s.transports[min(s.calls, len(s.transports)-1)]
	s.calls++
	s.mu.Unlock()

	return transport.RoundTrip(r)
}

var _ http.RoundTripper = (*sequenceRoundTripper)(nil)

// ErrRoundTripper returns an [http.RoundTripper] that closes the request body
// when present and returns err.
func ErrRoundTripper(err error) http.RoundTripper {
	return roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		if r.Body != nil {
			_ = r.Body.Close()
		}
		return nil, err
	})
}
