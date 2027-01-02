package formatdate

import (
	"strconv"
	"strings"
)

// number writes a number with at least count digits, in the locale's
// digits.
func (locale calendar) number(number int, count int) string {
	written := strconv.Itoa(number)
	if padding := count - len(written); padding > 0 {
		written = strings.Repeat("0", padding) + written
	}
	return locale.transliterate(written)
}

// transliterate writes the ASCII digits of text in the locale's digits.
func (locale calendar) transliterate(text string) string {
	digits := []rune(locale.digits)
	if len(digits) != 10 || digits[0] == '0' {
		return text
	}
	return strings.Map(func(character rune) rune {
		if character >= '0' && character <= '9' {
			return digits[character-'0']
		}
		return character
	}, text)
}
