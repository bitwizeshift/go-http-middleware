// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package auth

// Subject is the verified outcome of authentication.
//
// ID and Scopes are independent and either may be absent: a credential issued
// to a machine may convey scopes while naming no entity, and a credential that
// names an entity may convey no scopes.
type Subject struct {
	// ID identifies the entity the credential was issued to, or is empty if the
	// credential names none.
	ID string

	// Scopes are the permissions the credential conveys, or is empty if the
	// credential conveys none.
	Scopes []string

	// Details contains optional, mechanism-specific information
	// established during authentication.
	//
	// The authenticator that returns the subject defines what this content looks
	// like. Callers must treat Details as read-only.
	Details any
}
