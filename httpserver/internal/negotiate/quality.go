// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package negotiate

// quality parses an HTTP qvalue as thousandths, or returns -1 for invalid
// input. RFC 9110, §12.4.2 permits at most three fractional digits.
func quality(value string) int {
	if len(value) == 0 || value[0] != '0' && value[0] != '1' {
		return -1
	}
	q := int(value[0]-'0') * 1000
	if len(value) == 1 {
		return q
	}
	if value[1] != '.' || len(value) > 5 {
		return -1
	}
	scale := 100
	for _, c := range value[2:] {
		if c < '0' || c > '9' || value[0] == '1' && c != '0' {
			return -1
		}
		q += int(c-'0') * scale
		scale /= 10
	}
	return q
}
