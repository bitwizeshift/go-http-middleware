// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package negotiate

// Matcher returns the index of the selected offer in the original list.
// Pass all field lines for one request, as returned by http.Header.Values.
// An absent field selects the first valid offer. If no offer is acceptable,
// ok is false. A Matcher can serve concurrent requests.
type Matcher func(values []string) (index int, ok bool)
