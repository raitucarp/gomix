package highlight

import (
	"strings"
	"unicode"

	"github.com/alecthomas/chroma/v2"
)

// tokenClass is the class of a token type, such as
// gomix-highlight__keyword-type for chroma.KeywordType.
func tokenClass(tokenType chroma.TokenType) string {
	return tokenClassPrefix + kebabCase(tokenType.String())
}

// kebabCase turns a CamelCase name into kebab-case: KeywordType becomes
// keyword-type.
func kebabCase(name string) string {
	var out strings.Builder
	for index, r := range name {
		if unicode.IsUpper(r) {
			if index > 0 {
				out.WriteByte('-')
			}
			r = unicode.ToLower(r)
		}
		out.WriteRune(r)
	}
	return out.String()
}
