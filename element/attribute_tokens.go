package element

import (
	"slices"
	"strings"
)

// addToken is the space-separated list tokens with token added, unless it
// is there already, for attributes that list values, such as aria-relevant.
func addToken(tokens string, token string) string {
	listed := strings.Fields(tokens)
	if slices.Contains(listed, token) {
		return tokens
	}
	return strings.Join(append(listed, token), " ")
}
