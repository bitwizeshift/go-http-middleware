// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package cache provides a middleware that stores a response and serves it
// to later requests for the same page.
//
// This package handles [Page] caching that can work with arbitrary underlying
// [Cache] mechanisms.
//
// # Caches
//
// Caching can be any generic mechanism that stores and retrieves data based on
// keys. This package deliberately is kept slim, and only provides a simple
// in-memory cache, [MemoryCache] -- but more effective/scalable solutions can
// be built on top of this. The contrib/redis module in this middleware project
// provides a Redis-backed cache implementation that can be used as a more
// scalable alternative to [MemoryCache].
package cache
