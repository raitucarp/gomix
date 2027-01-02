package gomix

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
)

// shortestSecret is the fewest bytes a secret may have: 256 bits.
const shortestSecret = 32

// sealer signs, and may encrypt, what the server hands the browser to
// hold, such as a session in a cookie, so the browser can neither read
// nor change it unnoticed. It seals with its first secret and opens with
// any, so a secret can be replaced without signing everyone out: put the
// new one first and keep the old one until its cookies have expired.
type sealer struct {
	keys    []sealingKeys
	encrypt bool
}

// sealingKeys are the keys one secret gives: one to sign with, one to
// encrypt with.
type sealingKeys struct {
	signing    []byte
	encryption cipher.AEAD
}

// errUnsealed is what opening something not sealed by the server returns.
var errUnsealed = errors.New("gomix: the value was not sealed by this server")

// newSealer derives the keys for purpose, such as "session", from each
// secret, so one secret serves many purposes without one's seal opening
// another's.
func newSealer(purpose string, secrets [][]byte, encrypt bool) (*sealer, error) {
	if len(secrets) == 0 {
		return nil, errors.New("gomix: sealing needs a secret")
	}
	sealing := &sealer{encrypt: encrypt}
	for index, secret := range secrets {
		if len(secret) < shortestSecret {
			return nil, fmt.Errorf("gomix: secret %d has %d bytes; it needs %d or more", index+1, len(secret), shortestSecret)
		}
		signing, err := hkdf.Key(sha256.New, secret, nil, "gomix "+purpose+" signing", 32)
		if err != nil {
			return nil, err
		}
		encryptionKey, err := hkdf.Key(sha256.New, secret, nil, "gomix "+purpose+" encryption", 32)
		if err != nil {
			return nil, err
		}
		block, err := aes.NewCipher(encryptionKey)
		if err != nil {
			return nil, err
		}
		aead, err := cipher.NewGCM(block)
		if err != nil {
			return nil, err
		}
		sealing.keys = append(sealing.keys, sealingKeys{signing: signing, encryption: aead})
	}
	return sealing, nil
}

// seal writes payload for the browser to hold, bound to name, such as
// the cookie's, so it cannot be moved to another cookie: signed, or
// encrypted, which signs it too.
func (sealing *sealer) seal(name string, payload []byte) string {
	keys := sealing.keys[0]
	if sealing.encrypt {
		nonce := make([]byte, keys.encryption.NonceSize())
		rand.Read(nonce)
		sealed := keys.encryption.Seal(nonce, nonce, payload, []byte(name))
		return base64.RawURLEncoding.EncodeToString(sealed)
	}
	encoded := base64.RawURLEncoding.EncodeToString(payload)
	return encoded + "." + base64.RawURLEncoding.EncodeToString(signature(keys.signing, name, encoded))
}

// open reads back what seal wrote for name, with any of the secrets, or
// fails with errUnsealed.
func (sealing *sealer) open(name string, sealed string) ([]byte, error) {
	if sealing.encrypt {
		data, err := base64.RawURLEncoding.DecodeString(sealed)
		if err != nil {
			return nil, errUnsealed
		}
		for _, keys := range sealing.keys {
			size := keys.encryption.NonceSize()
			if len(data) < size {
				return nil, errUnsealed
			}
			if payload, err := keys.encryption.Open(nil, data[:size], data[size:], []byte(name)); err == nil {
				return payload, nil
			}
		}
		return nil, errUnsealed
	}
	encoded, signed, found := strings.Cut(sealed, ".")
	if !found {
		return nil, errUnsealed
	}
	given, err := base64.RawURLEncoding.DecodeString(signed)
	if err != nil {
		return nil, errUnsealed
	}
	for _, keys := range sealing.keys {
		if hmac.Equal(given, signature(keys.signing, name, encoded)) {
			return base64.RawURLEncoding.DecodeString(encoded)
		}
	}
	return nil, errUnsealed
}

// signature is the HMAC-SHA256 of name and encoded under key.
func signature(key []byte, name string, encoded string) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(name))
	mac.Write([]byte{0})
	mac.Write([]byte(encoded))
	return mac.Sum(nil)
}
