// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package logging

import (
	"cmp"
	"log/slog"
	"net/http"
	"time"

	"github.com/bitwizeshift/go-http-middleware/httpserver"
	"github.com/bitwizeshift/go-http-middleware/httpserver/internal/response"
)

// ResponseLogger is used to log HTTP responses as part of HTTP middleware.
//
// In general, the [http.Response] should not be considered fully authoritative
// for fields other than the status, headers, and content-length -- since
// it is difficult to capture the full response body accurately from the
// [ResponseWriter].
type ResponseLogger interface {
	// LogResponse logs the response to the given request, as well as how long the
	// request took to complete.
	LogResponse(latency time.Duration, req *http.Request, resp *http.Response)
}

// DefaultResponseLogger logs responses using the default [slog.Default] logger.
var DefaultResponseLogger ResponseLogger = &SlogResponseLogger{
	Logger: slog.Default(),
}

// SlogResponseLogger logs responses using a provided [slog.Logger].
//
// Responses log both the method and the request URI as the general message.
// It appends metadata information about both the request and the response as
// slog attributes, so that the underlying message can be easily captured
// and analyzed.
type SlogResponseLogger struct {
	// Logger is the underlying [slog.Logger] to use for logging responses.
	Logger *slog.Logger
}

// LogResponse logs the HTTP response for the given request using the
// underlying [slog.Logger].
func (rl *SlogResponseLogger) LogResponse(latency time.Duration, req *http.Request, resp *http.Response) {
	msg := req.Method + " " + req.URL.Redacted()
	attrs := requestAttrs(req)
	attrs = append(attrs, rl.responseAttrs(latency, resp)...)
	rl.Logger.LogAttrs(req.Context(), rl.level(resp), msg, attrs...)
}

func (rl *SlogResponseLogger) responseAttrs(latency time.Duration, resp *http.Response) []slog.Attr {
	return []slog.Attr{
		slog.String("status", resp.Status),
		slog.Int("status_code", resp.StatusCode),
		slog.Duration("latency", latency),
	}
}

func (rl *SlogResponseLogger) level(resp *http.Response) slog.Level {
	if resp.StatusCode >= 500 {
		return slog.LevelError
	}
	if resp.StatusCode >= 400 {
		return slog.LevelWarn
	}
	return slog.LevelInfo
}

var _ ResponseLogger = (*SlogResponseLogger)(nil)

// LogResponse returns a [Middleware] that logs the response using the provided
// [ResponseLogger]. If no ResponseLogger is provided, the
// [DefaultResponseLogger] which uses [slog.Logger] will be used.
//
// The supplied ResponseLogger will be called with the original [http.Request]
// and a semi-constructed [http.Response] with only the status, headers, and
// content-length being reliably populated. Other fields should not be relied
// on.
//
// This middleware does not interrupt the request.
func LogResponse(logger ResponseLogger) httpserver.Middleware {
	logger = cmp.Or(logger, DefaultResponseLogger)

	return httpserver.MiddlewareFunc(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rec := &response.Recorder{ResponseWriter: w}
			start := time.Now()

			next.ServeHTTP(rec, r)

			logger.LogResponse(time.Since(start), r, rec.Response()) //nolint:bodyclose // The recorded response has an empty body.
		})
	})
}
