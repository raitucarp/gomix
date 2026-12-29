package avatar

import (
	"strings"
	"unicode"
)

// Initials returns the initials of name: the first letters of its first
// and last words, in upper case, or the first letter of a one-word name.
// Letters outside the Latin script work too ("Émile Zola" gives "ÉZ").
func Initials(name string) string {
	var letters []rune
	for _, word := range strings.Fields(name) {
		if letter, found := firstLetter(word); found {
			letters = append(letters, letter)
		}
	}
	switch len(letters) {
	case 0:
		return ""
	case 1:
		return strings.ToUpper(string(letters[0]))
	default:
		return strings.ToUpper(string([]rune{letters[0], letters[len(letters)-1]}))
	}
}

// firstLetter returns the first letter or digit of word.
func firstLetter(word string) (rune, bool) {
	for _, letter := range word {
		if unicode.IsLetter(letter) || unicode.IsDigit(letter) {
			return letter, true
		}
	}
	return 0, false
}
