// Copyright Matthew Rodusek
// SPDX-License-Identifier: MIT OR Apache-2.0

package requestid

import (
	"cmp"
	"crypto/rand"
	"uuid"
)

// Generator generates a unique request ID that can be used to track a
// service request. The semantics of this type expect that implementations will
// produce some unique identifier for each request, whether it's pseudorandom,
// incremental, etc.
type Generator interface {
	// GenerateID returns the generated ID.
	//
	// It is an error to return an empty string from GenerateID.
	GenerateID() string
}

// GeneratorFunc is a function type that implements the [Generator] interface.
type GeneratorFunc func() string

// GenerateID implements the [Generator] interface for the [GeneratorFunc]
// type.
func (f GeneratorFunc) GenerateID() string {
	return f()
}

// DefaultGenerator is the default [Generator] used for generating request IDs.
// The default one uses UUID version 4 strings.
var DefaultGenerator = UUIDV4Generator()

// UUIDV4Generator returns a [Generator] that generates UUID version 4 strings.
func UUIDV4Generator() Generator {
	return GeneratorFunc(func() string {
		return uuid.NewV4().String()
	})
}

// UUIDV7Generator returns a [Generator] that generates UUID version 7 strings.
func UUIDV7Generator() Generator {
	return GeneratorFunc(func() string {
		return uuid.NewV7().String()
	})
}

// RandomID returns a [Generator] that uses cryptographically secure random
// bytes to generate a random string of the specified length, using the given
// alphabet.
//
// If the length is less than or equal to 0, a default string size will be
// selected. If the alphabet is empty, the default alphabet will be used which
// is uppercase alphanumeric characters.
func RandomID(length int, alphabet string) Generator {
	const defaultAlphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	alphabet = cmp.Or(alphabet, defaultAlphabet)
	length = cmp.Or(max(length, 0), 32)

	return GeneratorFunc(func() string {
		src := make([]byte, length)
		_, _ = rand.Read(src)
		for i := range src {
			src[i] = alphabet[int(src[i])%len(alphabet)]
		}
		return string(src)
	})
}
