package microblog

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
)

// passwordRounds is how many times PBKDF2 hashes a password: enough that
// trying guesses against a stolen hash is slow, as OWASP recommends for
// SHA-256.
const passwordRounds = 600_000

// Password is a password as it is kept: never the password itself, only
// a random salt and the hash of the two.
type Password struct {
	salt, hash []byte
}

// newPassword hashes a password with a new random salt, so two people
// with the same password have different hashes.
func newPassword(password string) Password {
	salt := make([]byte, 16)
	rand.Read(salt)
	return Password{salt: salt, hash: hashed(password, salt)}
}

// Matches reports whether password is this one. The comparison takes as
// long whatever the answer, so timing it tells an attacker nothing.
func (kept Password) Matches(password string) bool {
	return subtle.ConstantTimeCompare(hashed(password, kept.salt), kept.hash) == 1
}

// hashed is the password's hash with the salt.
func hashed(password string, salt []byte) []byte {
	key, err := pbkdf2.Key(sha256.New, password, salt, passwordRounds, 32)
	if err != nil {
		panic(err)
	}
	return key
}
