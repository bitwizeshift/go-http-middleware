// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package auth implements JSON Web Token (JWT) verification and authorization
// for the [github.com/bitwizeshift/go-http-middleware/httpserver/auth] package
// by leveraging the [github.com/golang-jwt/jwt/v5] library.
//
// This package provides utilies for doing basic [auth.Subject] identification
// from a given JWT, as well as provides a number of composable and reusable
// JWT [auth.Authorizer] implementations.
package auth
