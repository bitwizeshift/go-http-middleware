// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package rate

import (
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Headers reports a [Decision] to the client through response headers.
type Headers interface {
	// Write sets the fields of header that report decision, as seen at
	// now.
	Write(header http.Header, decision Decision, now time.Time)
}

// DraftHeaders returns [Headers] that writes the RateLimit-Policy and
// RateLimit fields of the IETF draft "RateLimit header fields for HTTP",
// draft-ietf-httpapi-ratelimit-headers, in the form of draft 08 and later.
//
// The fields are structured-field lists, so a chain of limits adds one item
// to each field rather than replacing the field:
//
//	RateLimit-Policy: "default";q=100;w=60
//	RateLimit: "default";r=42;t=17
//
// The q parameter is [Decision.Limit], w is [Decision.Window] in whole
// seconds, r is [Decision.Remaining], and t is the whole seconds from now
// until [Decision.Reset], rounded up.
func DraftHeaders(policy string) Headers {
	return &draftHeaders{Name: policy}
}

type draftHeaders struct {
	// Name is the policy name that both fields carry. It must be printable
	// ASCII. It is "default" if empty.
	Name string
}

// Write adds one item that reports decision to the RateLimit-Policy
// and RateLimit fields of header.
func (dhw *draftHeaders) Write(header http.Header, decision Decision, now time.Time) {
	name := dhw.name()
	header.Add("RateLimit-Policy", name+
		";q="+strconv.FormatInt(decision.Limit, 10)+
		";w="+strconv.FormatInt(int64(decision.Window/time.Second), 10))
	header.Add("RateLimit", name+
		";r="+strconv.FormatInt(decision.Remaining, 10)+
		";t="+strconv.FormatInt(dhw.retryAfter(decision, now), 10))
}

// retryAfter returns the whole seconds from now until decision resets,
// rounded up, or zero if the reset is not after now.
func (dhw *draftHeaders) retryAfter(decision Decision, now time.Time) int64 {
	delay := decision.Reset.Sub(now)
	if delay <= 0 {
		return 0
	}
	return int64((delay + time.Second - 1) / time.Second)
}

// name returns Name as a structured-field string.
func (dhw *draftHeaders) name() string {
	name := dhw.Name
	if name == "" {
		name = "default"
	}
	name = strings.ReplaceAll(name, `\`, `\\`)
	name = strings.ReplaceAll(name, `"`, `\"`)
	return `"` + name + `"`
}

var _ Headers = (*draftHeaders)(nil)

// GitHubHeaders is a [Headers] that writes the X-RateLimit-Limit,
// X-RateLimit-Remaining, and X-RateLimit-Reset fields in the form that the
// GitHub REST API uses. X-RateLimit-Reset is [Decision.Reset] in whole
// seconds since the Unix epoch, rounded up.
//
// Each field holds one value, so a chain of limits replaces the fields, and
// the innermost limit is the one the client sees.
func GitHubHeaders() Headers {
	return &gitHubHeaders{}
}

type gitHubHeaders struct{}

// Write sets the X-RateLimit fields of header to report decision.
func (ghw gitHubHeaders) Write(header http.Header, decision Decision, _ time.Time) {
	header.Set("X-RateLimit-Limit", strconv.FormatInt(decision.Limit, 10))
	header.Set("X-RateLimit-Remaining", strconv.FormatInt(decision.Remaining, 10))
	header.Set("X-RateLimit-Reset", strconv.FormatInt(ghw.unix(decision.Reset), 10))
}

// unix returns t in whole seconds since the Unix epoch, rounded up.
func (ghw gitHubHeaders) unix(t time.Time) int64 {
	sec := t.Unix()
	if t.Nanosecond() > 0 {
		sec++
	}
	return sec
}

var _ Headers = (*gitHubHeaders)(nil)

// ConcatHeaders returns [Headers] that concatenate all of the provided
// headers.
func ConcatHeaders(headers ...Headers) Headers {
	return concatHeaders(headers)
}

type concatHeaders []Headers

// Write calls each writer in chw with header, decision, and now.
func (chw concatHeaders) Write(header http.Header, decision Decision, now time.Time) {
	for _, writer := range chw {
		writer.Write(header, decision, now)
	}
}

var _ Headers = (*concatHeaders)(nil)
