// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package httpdefault

import (
	"context"
	"net"
	"net/http"
	"time"
)

// Client returns a new [http.Client] with a non-shared transport
// from [Transport].
//
// This is preferred in favor of [http.DefaultClient] since it guarantees
// that no global-use of this type may have been unintentionally modified by
// callers.
func Client() *http.Client {
	return &http.Client{
		Transport: Transport(),
	}
}

// Transport returns a newly constructed [http.Transport] with all the
// same defaults as [http.Transport], except with keep-alives disabled.
//
// This is preferred in favor of [http.DefaultTransport] since it guarantees
// that no global-use of this type may have been unintentionally modified by
// callers.
func Transport() *http.Transport {
	// Everything here up to the 'DisableKeepAlives' is from the net/http
	// definition for http.DefaultTransport.
	transport := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: defaultTransportDialContext(&net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,
		}),
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          100,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		DisableKeepAlives:     true,
	}
	return transport
}

func defaultTransportDialContext(dialer *net.Dialer) func(context.Context, string, string) (net.Conn, error) {
	return dialer.DialContext
}
