// Package subnet provides [net/http] middleware that admits or refuses a
// request based on the network its client connects from.
//
// This package enables providing whitelists and blacklists of IP address ranges
// by resolving the client's IP address from the initial [http.Request] and
// comparing it to the configured ranges.
package subnet
