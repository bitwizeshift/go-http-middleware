// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package auth

import (
	"net/http"

	"github.com/bitwizeshift/go-http-middleware/httpserver"
	"github.com/bitwizeshift/go-http-middleware/httpserver/auth/cred"
)

// Authenticate returns a [httpserver.Middleware] that establishes the [Subject]
// of each request with the authenticator and stores it in the request's
// context for any downstream events.
//
// A request that fails authentication will respond with an
// [http.StatusUnauthorized] status, and the request will not be forwarded to
// the next middleware.
//
// The response carries one "WWW-Authenticate" header for each
// [cred.CredentialError] of kind [cred.KindScheme] in the authentication error,
// in order. Each header names the authentication scheme of that failure.
func Authenticate(authenticator Authenticator) httpserver.Middleware {
	return httpserver.MiddlewareFunc(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			subject, err := authenticator.Authenticate(r)
			if err != nil {
				denyAuthentication(w, err)
				return
			}
			ctx := r.Context()
			ctx = WithSubject(ctx, subject)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	})
}

// Authorize returns a [httpserver.Middleware] that applies authorizer to the
// [Subject] carried by each request.
//
// A request carrying no [Subject] will respond with a [http.StatusUnauthorized],
// so that a chain omitting [Authenticate] denies rather than admits.
// A request refused by an authorizor will surface an [http.StatusForbidden].
// In either failure case, the request is not forwarded to the next middleware.
func Authorize(authorizer Authorizer) httpserver.Middleware {
	return httpserver.MiddlewareFunc(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			subject, ok := SubjectFrom(r.Context())
			if !ok {
				denyAuthentication(w, &AuthenticationError{})
				return
			}
			if err := authorizer.Authorize(r, subject); err != nil {
				http.Error(w, http.StatusText(http.StatusForbidden), http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	})
}

func denyAuthentication(w http.ResponseWriter, err error) {
	status := http.StatusUnauthorized

	for _, scheme := range failedSchemes(err) {
		w.Header().Add("WWW-Authenticate", scheme)
	}
	http.Error(w, http.StatusText(status), status)
}

// failedSchemes returns the authentication scheme of each scheme-based
// [cred.CredentialError] in the tree of err, in depth-first order.
func failedSchemes(err error) []string {
	switch e := err.(type) { //nolint:errorlint // This function walks the error tree.
	case *cred.CredentialError:
		if e.Kind == cred.KindScheme && e.Field != "" {
			return []string{e.Field}
		}
	case interface{ Unwrap() error }:
		return failedSchemes(e.Unwrap())
	case interface{ Unwrap() []error }:
		var schemes []string
		for _, err := range e.Unwrap() {
			schemes = append(schemes, failedSchemes(err)...)
		}
		return schemes
	}
	return nil
}
