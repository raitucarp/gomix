package hyperscript

import (
	"encoding/hex"
	"strings"

	"github.com/raitucarp/gomix/internal/generatedname"
)

// An interpolation stands in a template's markup for the expression it
// reads, under a name that rendering HTML leaves as it is, until the
// template swaps it back. The name holds the expression itself, in
// hexadecimal digits, so nothing is kept for it: a server whose templates
// read new expressions on every page holds no more for it than for any
// other text of the page.

// interpolationKind starts an interpolation's name, after gomix.
const interpolationKind = "Interpolation"

// interpolationEnd ends the expression's digits in an interpolation's
// name, and the name itself: no hexadecimal digit nor generated name's
// number holds it.
const interpolationEnd = "x"

// interpolation gives source a name that rendering HTML leaves as it is,
// to swap back after: a generated name of its own, as every name a page
// holds is, with source written in it.
func interpolation(source string) string {
	return GeneratedName(interpolationKind+hex.EncodeToString([]byte(source))+interpolationEnd) + interpolationEnd
}

// fillInterpolations swaps every interpolation's name in rendered for its
// expression.
func fillInterpolations(rendered string) string {
	start := "gomix" + interpolationKind
	index := strings.Index(rendered, start)
	if index < 0 {
		return rendered
	}
	var filled strings.Builder
	filled.Grow(len(rendered))
	for index >= 0 {
		rest := rendered[index+len(start):]
		source, length, isName := readInterpolation(rest)
		if isName {
			filled.WriteString(rendered[:index])
			filled.WriteString(source)
			rendered = rest[length:]
		} else {
			filled.WriteString(rendered[:index+len(start)])
			rendered = rest
		}
		index = strings.Index(rendered, start)
	}
	filled.WriteString(rendered)
	return filled.String()
}

// readInterpolation reads the expression an interpolation's name holds
// from text, the name after its start, and how long that rest of the name
// is. It reports false when text holds no interpolation's name.
func readInterpolation(text string) (source string, length int, isName bool) {
	digits, afterDigits, found := strings.Cut(text, interpolationEnd)
	if !found {
		return "", 0, false
	}
	decoded, err := hex.DecodeString(digits)
	if err != nil {
		return "", 0, false
	}
	number, _, found := strings.Cut(afterDigits, interpolationEnd)
	if !found || !generatedname.Contains(number) {
		return "", 0, false
	}
	return string(decoded), len(digits) + len(interpolationEnd) + len(number) + len(interpolationEnd), true
}
