package booking

import "crypto/rand"

// referenceLetters are the letters and digits of a booking reference,
// without those easily mistaken for each other: no 0 or O, no 1, I or L.
const referenceLetters = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"

// referenceLength is how many characters a reference has: enough that a
// reference cannot be guessed.
const referenceLength = 8

// newReference is a random booking reference, such as K7QM2XWA.
func newReference() string {
	reference := make([]byte, referenceLength)
	for index := range reference {
		reference[index] = referenceLetters[randomBelow(len(referenceLetters))]
	}
	return string(reference)
}

// randomBelow is a random number from 0 to below limit, from the
// operating system's secure source.
func randomBelow(limit int) int {
	var buffer [1]byte
	for {
		if _, err := rand.Read(buffer[:]); err != nil {
			panic(err)
		}
		// Bytes past the last whole multiple of limit would favour the
		// first letters, so they are drawn again.
		if int(buffer[0]) < 256-256%limit {
			return int(buffer[0]) % limit
		}
	}
}
