// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package cred provides credential readers for the credentials that Google
// Cloud products attach to a request.
//
// Each reader implements
// [github.com/bitwizeshift/go-http-middleware/httpserver/auth/cred.CredentialReader],
// and is meant to be composed with a verifier through
// [github.com/bitwizeshift/go-http-middleware/httpserver/auth.TokenAuthenticator].
package cred
