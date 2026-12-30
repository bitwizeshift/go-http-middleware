// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package loggingtest

import (
	"net/http"
	"time"

	"github.com/bitwizeshift/go-http-middleware/httpserver/telemetry/logging"
)

// SpyRequestLogger is a [telemetry.RequestLogger] that records each request
// it logs.
type SpyRequestLogger struct {
	// Requests holds each request, in the order logged.
	Requests []*http.Request
}

// LogRequest appends req to Requests.
func (l *SpyRequestLogger) LogRequest(req *http.Request) {
	l.Requests = append(l.Requests, req)
}

var _ logging.RequestLogger = (*SpyRequestLogger)(nil)

// ResponseLog is one call to [SpyResponseLogger.LogResponse].
type ResponseLog struct {
	Latency  time.Duration
	Request  *http.Request
	Response *http.Response
}

// SpyResponseLogger is a [telemetry.ResponseLogger] that records each
// response it logs.
type SpyResponseLogger struct {
	// Logs holds each call, in the order logged.
	Logs []ResponseLog
}

// LogResponse appends the call to Logs.
func (l *SpyResponseLogger) LogResponse(latency time.Duration, req *http.Request, resp *http.Response) {
	l.Logs = append(l.Logs, ResponseLog{
		Latency:  latency,
		Request:  req,
		Response: resp,
	})
}

// Requests returns all logged [http.Request] objects.
func (l *SpyResponseLogger) Requests() []*http.Request {
	requests := make([]*http.Request, 0, len(l.Logs))
	for _, log := range l.Logs {
		requests = append(requests, log.Request)
	}
	return requests
}

// Responses returns all logged [http.Response] objects.
func (l *SpyResponseLogger) Responses() []*http.Response {
	responses := make([]*http.Response, 0, len(l.Logs))
	for _, log := range l.Logs {
		responses = append(responses, log.Response) //nolint:bodyclose // The recorded response has an empty body.
	}
	return responses
}

// Latencies returns all logged [time.Duration] latencies.
func (l *SpyResponseLogger) Latencies() []time.Duration {
	latencies := make([]time.Duration, 0, len(l.Logs))
	for _, log := range l.Logs {
		latencies = append(latencies, log.Latency)
	}
	return latencies
}

var _ logging.ResponseLogger = (*SpyResponseLogger)(nil)
