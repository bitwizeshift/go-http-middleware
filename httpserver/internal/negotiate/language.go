// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package negotiate

import (
	"slices"
	"strings"
)

type languageNegotiator struct {
	tags    []string
	index   map[string]int
	longest int
}

// Languages builds an Accept-Language matcher using RFC 4647 lookup.
// Equal weights retain client order. A wildcard supplies a fallback in
// server order. Tags that fail basic language range syntax are ignored.
func Languages(tags ...string) Matcher {
	n := languageNegotiator{index: make(map[string]int, len(tags))}
	for i, value := range tags {
		tag := strings.ToLower(value)
		if !validLanguageRange(tag) {
			continue
		}
		if _, exists := n.index[tag]; !exists {
			n.tags = append(n.tags, tag)
			n.index[tag] = i
			n.longest = max(n.longest, len(tag))
		}
	}
	return n.match
}

func (n languageNegotiator) match(values []string) (int, bool) {
	if len(values) == 0 && len(n.tags) > 0 {
		return n.index[n.tags[0]], true
	}

	prefs := parseAcceptLanguage(values)
	for _, requested := range prefs.ordered {
		// RFC 4647 lookup exhausts each range before trying the next one.
		for tag := requested; tag != ""; tag = parentLanguage(tag) {
			// Avoid hashing long prefixes that cannot match any offer.
			if len(tag) > n.longest {
				continue
			}
			if i, ok := n.index[tag]; ok && !prefs.excluded(tag) {
				return i, true
			}
		}
	}
	if prefs.weights["*"] > 0 {
		for _, tag := range n.tags {
			if !prefs.excluded(tag) {
				return n.index[tag], true
			}
		}
	}
	return 0, false
}

// parentLanguage removes the rightmost subtag and any extension singleton
// it leaves behind, as specified in RFC 4647, §3.4.
func parentLanguage(tag string) string {
	i := strings.LastIndexByte(tag, '-')
	if i < 0 {
		return ""
	}
	if i >= 2 && tag[i-2] == '-' {
		i -= 2
	}
	if i == 1 {
		return ""
	}
	return tag[:i]
}

type languagePreferences struct {
	ordered []string
	weights map[string]int
}

// excluded applies the most specific explicit rejection. For example,
// "fr;q=0, fr-CA" permits Canadian French but excludes other French tags.
func (prefs languagePreferences) excluded(tag string) bool {
	for tag != "" {
		if q, ok := prefs.weights[tag]; ok {
			return q == 0
		}
		tag = parentLanguage(tag)
	}
	return false
}

func parseAcceptLanguage(values []string) languagePreferences {
	prefs := languagePreferences{weights: make(map[string]int)}
	for _, value := range values {
		for member := range strings.SplitSeq(value, ",") {
			raw, param, weighted := strings.Cut(member, ";")
			tag := strings.ToLower(strings.TrimSpace(raw))
			if tag != "*" && !validLanguageRange(tag) {
				continue
			}
			q := 1000
			if weighted {
				name, weight, ok := strings.Cut(param, "=")
				if !ok || !strings.EqualFold(strings.TrimSpace(name), "q") {
					continue
				}
				q = quality(strings.TrimSpace(weight))
				if q < 0 {
					continue
				}
			}
			if _, seen := prefs.weights[tag]; seen {
				continue
			}
			prefs.weights[tag] = q
			if q > 0 && tag != "*" {
				prefs.ordered = append(prefs.ordered, tag)
			}
		}
	}
	slices.SortStableFunc(prefs.ordered, func(a, b string) int {
		return prefs.weights[b] - prefs.weights[a]
	})
	return prefs
}

// validLanguageRange checks the basic language range syntax of RFC 4647,
// §2.1. The first subtag is alphabetic and later subtags allow digits too.
func validLanguageRange(tag string) bool {
	first := true
	for part := range strings.SplitSeq(tag, "-") {
		if len(part) == 0 || len(part) > 8 {
			return false
		}
		for _, c := range part {
			if c >= 'a' && c <= 'z' || !first && c >= '0' && c <= '9' {
				continue
			}
			return false
		}
		first = false
	}
	return true
}
