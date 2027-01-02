package calendar

import (
	"strconv"
	"strings"
)

// latinDigits are the digits of a locale that sets none.
const latinDigits = "0123456789"

// decimal writes a number in decimal, in the locale's digits.
func (locale Locale) decimal(number int) string {
	written := strconv.Itoa(number)
	digits := []rune(locale.digits())
	if len(digits) != 10 || digits[0] == '0' {
		return written
	}
	return strings.Map(func(character rune) rune {
		if character >= '0' && character <= '9' {
			return digits[character-'0']
		}
		return character
	}, written)
}

// digits are the digits the locale writes numbers in, zero first.
func (locale Locale) digits() string {
	if locale.Digits == "" {
		return latinDigits
	}
	return locale.Digits
}
