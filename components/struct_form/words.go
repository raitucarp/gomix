package struct_form

import (
	"strings"
	"unicode"
)

// words turns a Go field name into a label: "EmailAddress" becomes
// "Email address", and a run of capitals such as "URL" stays one word.
func words(name string) string {
	runes := []rune(name)
	var label strings.Builder
	for position, letter := range runes {
		startsWord := position > 0 && unicode.IsUpper(letter) &&
			(unicode.IsLower(runes[position-1]) ||
				(position+1 < len(runes) && unicode.IsLower(runes[position+1]) && unicode.IsUpper(runes[position-1])))
		if startsWord {
			label.WriteRune(' ')
		}
		if position > 0 && startsWord && !isAcronymAt(runes, position) {
			letter = unicode.ToLower(letter)
		}
		label.WriteRune(letter)
	}
	return label.String()
}

// isAcronymAt reports whether the word starting at position is written in
// capitals, such as the "URL" of "HomeURL".
func isAcronymAt(runes []rune, position int) bool {
	return position+1 < len(runes) && unicode.IsUpper(runes[position+1])
}
