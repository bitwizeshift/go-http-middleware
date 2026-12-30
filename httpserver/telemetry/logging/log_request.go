// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package logging

import (
	"cmp"
	"log/slog"
	"net/http"

	"github.com/bitwizeshift/go-http-middleware/httpserver"
)

// RequestLogger logs an HTTP request as part of HTTP middleware.
type RequestLogger interface {
	// LogRequest logs req.
	LogRequest(req *http.Request)
}

// DefaultRequestLogger is the default implementation of [RequestLogger] that
// returns a log message in the format "METHOD PATH", where METHOD is the HTTP
// method of the request and PATH is the URL path of the request.
var DefaultRequestLogger RequestLogger = &SlogRequestLogger{
	Logger: slog.Default(),
}

// SlogRequestLogger logs requests with a [slog.Logger].
//
// The message is the method and the request URI. The host and the query
// values are attributes of the entry.
type SlogRequestLogger struct {
	// Logger receives the entries.
	Logger *slog.Logger
}

// LogRequest logs req at [slog.LevelInfo].
func (rl *SlogRequestLogger) LogRequest(req *http.Request) {
	msg := req.Method + " " + req.URL.RequestURI()
	rl.Logger.LogAttrs(req.Context(), slog.LevelInfo, msg, requestAttrs(req)...)
}

var _ RequestLogger = (*SlogRequestLogger)(nil)

// requestAttrs returns the attributes that describe req.
func requestAttrs(req *http.Request) []slog.Attr {
	query := req.URL.Query()

	queryAttrs := make([]any, 0, len(query))
	for key := range query {
		queryAttrs = append(queryAttrs, slog.String(key, query.Get(key)))
	}

	return []slog.Attr{
		slog.String("host", req.Host),
		slog.Group("query", queryAttrs...),
	}
}

// LogRequest returns a [Middleware] that logs the request using the provided
// [slog.LogRequest] and [RequestLogger]. If no [RequestLogger] is provided, the
// default [RequestLogger] will be used.
//
// If the provided [RequestLogger] implements [RequestAttrer], the attributes returned
// by [RequestAttrer.LogAttrs] will be included in the log entry. If the provided
// [RequestLogger] implements [slog.Leveler], the log level returned by
// [slog.Leveler.Level] will be used for the log entry.
//
// This middleware does not interrupt the request.
func LogRequest(logger RequestLogger) httpserver.Middleware {
	logger = cmp.Or(logger, DefaultRequestLogger)

	return httpserver.MiddlewareFunc(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			logger.LogRequest(r)

			next.ServeHTTP(w, r)
		})
	})
}
