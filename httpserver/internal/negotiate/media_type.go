// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package negotiate

import (
	"iter"
	"mime"
	"strings"
)

type mediaOffer struct {
	index int
	mediaRange
}

type mediaNegotiator []mediaOffer

// MediaTypes builds an Accept matcher for concrete media types. The most
// specific matching range determines each type's weight. Equal weights
// favor the first offer. Invalid and wildcard offers are ignored.
func MediaTypes(types ...string) Matcher {
	offers := make(mediaNegotiator, 0, len(types))
	for i, value := range types {
		m, ok := parseMediaRange(value)
		if !ok || m.major == "*" || m.minor == "*" {
			continue
		}
		if _, weighted := m.params["q"]; weighted {
			continue
		}
		offers = append(offers, mediaOffer{i, m})
	}
	return offers.match
}

func (offers mediaNegotiator) match(values []string) (int, bool) {
	if len(values) == 0 && len(offers) > 0 {
		return offers[0].index, true
	}

	ranges := parseAccept(values)
	best, bestWeight := 0, 0
	for _, offer := range offers {
		if weight := offer.weight(ranges); weight > bestWeight {
			best, bestWeight = offer.index, weight
		}
	}
	return best, bestWeight > 0
}

type mediaRange struct {
	major, minor string
	params       map[string]string
	q            int
}

func parseMediaRange(value string) (mediaRange, bool) {
	base, params, err := mime.ParseMediaType(value)
	major, minor, ok := strings.Cut(base, "/")
	if err != nil || !ok || major == "*" && minor != "*" || strings.ContainsAny(value, "\r\n") {
		return mediaRange{}, false
	}
	if charset, ok := params["charset"]; ok {
		params["charset"] = strings.ToLower(charset)
	}
	return mediaRange{major: major, minor: minor, params: params, q: 1000}, true
}

func parseAccept(values []string) []mediaRange {
	var ranges []mediaRange
	for _, value := range values {
		for member := range mediaRanges(value) {
			m, ok := parseMediaRange(member)
			if !ok {
				continue
			}
			if q, exists := m.params["q"]; exists {
				delete(m.params, "q")
				m.q = quality(q)
				if m.q < 0 {
					continue
				}
			}
			ranges = append(ranges, m)
		}
	}
	return ranges
}

// mediaRanges splits a field line at commas outside quoted parameter values.
func mediaRanges(value string) iter.Seq[string] {
	return func(yield func(string) bool) {
		start, quoted := 0, false
		for i := 0; i < len(value); i++ {
			switch value[i] {
			case '\\':
				if quoted {
					i++
				}
			case '"':
				quoted = !quoted
			case ',':
				if !quoted {
					if !yield(value[start:i]) {
						return
					}
					start = i + 1
				}
			}
		}
		yield(value[start:])
	}
}

// weight prefers exact types over type wildcards over */*. Within a type,
// more matching parameters take precedence. Even q=0 overrides a less
// specific range, so a wildcard cannot undo an explicit rejection.
func (offer mediaOffer) weight(ranges []mediaRange) int {
	bestRank, bestParams, weight := -1, -1, 0
	for _, r := range ranges {
		rank := r.specificity(offer.mediaRange)
		if rank < 0 || rank < bestRank || rank == bestRank && len(r.params) <= bestParams {
			continue
		}
		bestRank, bestParams, weight = rank, len(r.params), r.q
	}
	return weight
}

// specificity returns -1 for a range that does not apply to offer.
func (m mediaRange) specificity(offer mediaRange) int {
	if m.major != "*" && m.major != offer.major || m.minor != "*" && m.minor != offer.minor {
		return -1
	}
	for name, value := range m.params {
		if other, ok := offer.params[name]; !ok || other != value {
			return -1
		}
	}
	switch {
	case m.major == "*":
		return 0
	case m.minor == "*":
		return 1
	default:
		return 2
	}
}
