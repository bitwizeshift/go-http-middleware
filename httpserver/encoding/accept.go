// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package encoding

import (
	"net/http"
	"strconv"
	"strings"
)

// The header fields of content negotiation, from RFC 9110.
const (
	headerAcceptEncoding  = "Accept-Encoding"
	headerContentEncoding = "Content-Encoding"
	headerContentLength   = "Content-Length"
	headerContentType     = "Content-Type"
	headerVary            = "Vary"
)

// The tokens with a fixed meaning in Accept-Encoding and Content-Encoding.
const (
	tokenAny      = "*"
	tokenIdentity = "identity"
)

// weights holds the weight of each token an Accept-Encoding value names. Each
// token is lowercase.
type weights map[string]float64

// parseAccept parses an Accept-Encoding value, per RFC 9110 section 12.5.3.
func parseAccept(value string) weights {
	ws := weights{}
	for member := range strings.SplitSeq(value, ",") {
		token, q := parseMember(member)
		if token != "" {
			ws[token] = q
		}
	}
	return ws
}

// parseMember parses one member of an Accept-Encoding value into its token and
// weight. A member without a weight has a weight of 1.
func parseMember(member string) (string, float64) {
	token, params, _ := strings.Cut(member, ";")
	token = strings.ToLower(strings.TrimSpace(token))

	q := 1.0
	for param := range strings.SplitSeq(params, ";") {
		name, value, _ := strings.Cut(param, "=")
		if strings.ToLower(strings.TrimSpace(name)) != "q" {
			continue
		}
		if f, err := strconv.ParseFloat(strings.TrimSpace(value), 64); err == nil {
			q = f
		}
	}
	return token, q
}

// weight returns the weight of name, or the weight of "*" when the value does
// not name it. It returns 0 for a token the client refuses.
func (ws weights) weight(name string) float64 {
	if q, ok := ws[strings.ToLower(name)]; ok {
		return q
	}
	return ws[tokenAny]
}

// SelectEncoding returns the coding among codings that the client of r
// prefers, per the "Accept-Encoding" header of r. It reports false when the
// client accepts none of the specified codings, or when no coding has a non-nil
// [ResponseEncoder].
//
// A coding that the header does not name takes the weight of "*". On an
// equal weight, the first coding in codings wins.
func SelectEncoding(r *http.Request, codings ...Encoding) (Encoding, bool) {
	ws := parseAccept(r.Header.Get(headerAcceptEncoding))

	var best Encoding
	var bestWeight float64
	for _, coding := range codings {
		if coding.Encoder == nil {
			continue
		}
		if q := ws.weight(coding.Name); q > bestWeight {
			best, bestWeight = coding, q
		}
	}
	return best, bestWeight > 0
}
