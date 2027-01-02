package element

import (
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"strings"
)

// IntegrityHash is a hash a fetched script or stylesheet must match, or
// the browser refuses it: the algorithm, a dash and the digest in base64,
// as "sha384-oqVuAfXR…". Compute one from the file with SHA256Integrity,
// SHA384Integrity or SHA512Integrity, or paste the one a library
// publishes.
type IntegrityHash string

// SHA256Integrity hashes content with SHA-256.
func SHA256Integrity(content []byte) IntegrityHash {
	digest := sha256.Sum256(content)
	return integrityHash("sha256", digest[:])
}

// SHA384Integrity hashes content with SHA-384, the algorithm most
// libraries publish.
func SHA384Integrity(content []byte) IntegrityHash {
	digest := sha512.Sum384(content)
	return integrityHash("sha384", digest[:])
}

// SHA512Integrity hashes content with SHA-512.
func SHA512Integrity(content []byte) IntegrityHash {
	digest := sha512.Sum512(content)
	return integrityHash("sha512", digest[:])
}

// integrityHash writes a digest with its algorithm.
func integrityHash(algorithm string, digest []byte) IntegrityHash {
	return IntegrityHash(algorithm + "-" + base64.StdEncoding.EncodeToString(digest))
}

// integrityList writes several hashes as the integrity attribute takes
// them: the resource must match one of them.
func integrityList(hashes []IntegrityHash) string {
	written := make([]string, len(hashes))
	for index, hash := range hashes {
		written[index] = string(hash)
	}
	return strings.Join(written, " ")
}
