// Package rate provides the parts of a request rate limit.
//
// This package provides [Limiter] implementations that can be provided to the
// base limit package's Request object for limiting rate-requests.
//
// The responsibilities of this package are divided into 3 main parts:
//
//   - [Counter]: This is just a generalized abstraction for counting requests
//     against a key over time. This gives a few basic pieces of information,
//     such as the number of requests made in the _current_ period, as well as
//     the requests made in the _previous_ period. The reason for this divide is
//     to enable things like sliding-window rate-limiting for more smooth
//     transitions.
//
//   - [Limiter]: This is just a general abstraction for deciding whether a key
//     may be limited. The most common cases for this are fixed-window and
//     sliding-window approaches, which utilize the [Counter] to determine when
//     to enforce rate limits.
//
//   - [Headers]: This provides the general set of headers that rate limit
//     http requests will typically report.
//
// This package does not provide middleware; the middleware is defined in the
// parent limit package.
package rate
