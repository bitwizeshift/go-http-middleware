// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package auth provides authentication and authorization middleware for
// [net/http] servers.
//
// This package is divided into logically related abstractions that model
// themselves after authn and authz respectively:
//
//  1. [Authenticator] - verifies that the request carries a credential issued by
//     a trusted authority, and stores the resulting [Subject].
//  2. [Authorizer] - applies authorization rules to a [Subject] already
//     established by [Authenticator], and ensuring that the subject has all of
//     the necessary permissions.
//
// This separation allows authentication to be applied once to a server while
// authorization is applied per route.
//
// The underlying middleware is built from the above abstractions.
package auth
