package googlefonts

import (
	"strings"

	"github.com/raitucarp/gomix/styles"
)

// asFontFamily is the style that sets an element's font-family to the
// family.
func (fontKind googleFontKind) asFontFamily() styles.ApplyProp {
	return func(s *styles.Style) styles.StyleProp {
		return &styles.Properties{
			"font-family": quotedFamily(string(fontKind)),
		}
	}
}

// quotedFamily writes a family name as a CSS string. CSS reads an unquoted
// name only when no word of it starts with a digit, as in "M PLUS 1p", so
// every name is quoted.
func quotedFamily(name string) string {
	escaped := strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(name)
	return `"` + escaped + `"`
}
