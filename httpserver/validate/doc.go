// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package validate provides [net/http] middleware that performs validation on
// the incoming requests.
//
// None of the validation middleware modifies the request in any way; it will
// only reject requests that do not pass validation with the semantically
// appropriate http status code.
package validate
