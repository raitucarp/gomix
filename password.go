package gomix

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// PasswordHash is a password as an app keeps it: never the password
// itself, only its argon2id hash with a random salt and the cost it was
// hashed at, written the way other tools read it:
//
//	$argon2id$v=19$m=19456,t=2,p=1$<salt>$<hash>
//
// Keep it as text, in a database column or a file.
type PasswordHash string

// PasswordCost is how hard hashing a password is: memory in kibibytes,
// passes over it, and threads. The harder, the slower a stolen hash is to
// guess, and the slower signing in.
type PasswordCost struct {
	Memory  uint32
	Passes  uint32
	Threads uint8
}

// DefaultPasswordCost is the cost OWASP recommends for argon2id at
// least: 19 MiB, two passes, one thread.
var DefaultPasswordCost = PasswordCost{Memory: 19 * 1024, Passes: 2, Threads: 1}

// The sizes of a salt and of a hash, in bytes.
const (
	passwordSaltSize = 16
	passwordHashSize = 32
)

// errNotAPasswordHash is what reading text that is no argon2id hash
// returns.
var errNotAPasswordHash = errors.New("gomix: not an argon2id password hash")

// HashPassword hashes password at DefaultPasswordCost with a new random
// salt, so two people with one password have different hashes.
func HashPassword(password string) PasswordHash {
	return HashPasswordAt(password, DefaultPasswordCost)
}

// HashPasswordAt hashes password at cost with a new random salt.
func HashPasswordAt(password string, cost PasswordCost) PasswordHash {
	salt := make([]byte, passwordSaltSize)
	rand.Read(salt)
	hash := argon2.IDKey([]byte(password), salt, cost.Passes, cost.Memory, cost.Threads, passwordHashSize)
	encoding := base64.RawStdEncoding
	return PasswordHash(fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, cost.Memory, cost.Passes, cost.Threads, encoding.EncodeToString(salt), encoding.EncodeToString(hash)))
}

// Matches is whether password is the one hashed. The comparison takes as
// long whatever the answer, so timing it tells an attacker nothing.
func (hash PasswordHash) Matches(password string) bool {
	cost, salt, kept, err := hash.parts()
	if err != nil {
		return false
	}
	given := argon2.IDKey([]byte(password), salt, cost.Passes, cost.Memory, cost.Threads, uint32(len(kept)))
	return subtle.ConstantTimeCompare(given, kept) == 1
}

// NeedsRehash is whether the hash was made at a cost other than cost, or
// is no argon2id hash: hash the password again, when the visitor signs in
// and the password is at hand, to move to a new cost.
func (hash PasswordHash) NeedsRehash(cost PasswordCost) bool {
	kept, _, _, err := hash.parts()
	return err != nil || kept != cost
}

// parts reads the hash back into its cost, salt and hash.
func (hash PasswordHash) parts() (PasswordCost, []byte, []byte, error) {
	fields := strings.Split(string(hash), "$")
	if len(fields) != 6 || fields[1] != "argon2id" {
		return PasswordCost{}, nil, nil, errNotAPasswordHash
	}
	var version int
	if _, err := fmt.Sscanf(fields[2], "v=%d", &version); err != nil || version != argon2.Version {
		return PasswordCost{}, nil, nil, errNotAPasswordHash
	}
	var cost PasswordCost
	if _, err := fmt.Sscanf(fields[3], "m=%d,t=%d,p=%d", &cost.Memory, &cost.Passes, &cost.Threads); err != nil {
		return PasswordCost{}, nil, nil, errNotAPasswordHash
	}
	salt, err := base64.RawStdEncoding.DecodeString(fields[4])
	if err != nil {
		return PasswordCost{}, nil, nil, errNotAPasswordHash
	}
	kept, err := base64.RawStdEncoding.DecodeString(fields[5])
	if err != nil || len(kept) == 0 {
		return PasswordCost{}, nil, nil, errNotAPasswordHash
	}
	return cost, salt, kept, nil
}
