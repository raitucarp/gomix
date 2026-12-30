package formatnumber

import (
	"strconv"
	"strings"
)

// roundFraction writes a non-negative value with at least minimum and at
// most maximum fraction digits. It rounds half away from zero on the
// shortest decimal form of the value, as Intl.NumberFormat does, so 1.005
// rounds to 1.01 rather than to the 1.00 of its binary value.
func roundFraction(value float64, minimum int, maximum int) (integer string, fraction string) {
	integer, fraction, _ = strings.Cut(strconv.FormatFloat(value, 'f', -1, 64), ".")
	if len(fraction) > maximum {
		roundUp := fraction[maximum] >= '5'
		digits := integer + fraction[:maximum]
		if roundUp {
			digits = increment(digits)
		}
		integerLength := len(digits) - maximum
		integer, fraction = digits[:integerLength], digits[integerLength:]
	}
	fraction = strings.TrimRight(fraction, "0")
	for len(fraction) < minimum {
		fraction += "0"
	}
	if integer == "" {
		integer = "0"
	}
	return integer, fraction
}

// increment adds one to the last digit of a string of decimal digits,
// carrying as far as needed: "199" becomes "200", "99" becomes "100".
func increment(digits string) string {
	bytes := []byte(digits)
	for index := len(bytes) - 1; index >= 0; index-- {
		if bytes[index] < '9' {
			bytes[index]++
			return string(bytes)
		}
		bytes[index] = '0'
	}
	return "1" + string(bytes)
}

// significantFractionDigits is how many fraction digits keep two
// significant digits of value, and none once value has two integer
// digits: the rounding of compact notation (1.2K, 12K, 123K).
func significantFractionDigits(value float64) int {
	if value >= 10 || value == 0 {
		return 0
	}
	digits := 1
	for scaled := value; scaled < 1; scaled *= 10 {
		digits++
	}
	return digits
}

// group inserts the locale's group separator every three integer digits.
func group(integer string, locale numberSymbols) string {
	if len(integer) <= 3 || len(integer) < 3+locale.minimumGrouping {
		return integer
	}
	var grouped strings.Builder
	head := len(integer) % 3
	if head > 0 {
		grouped.WriteString(integer[:head])
	}
	for index := head; index < len(integer); index += 3 {
		if index > 0 {
			grouped.WriteString(locale.group)
		}
		grouped.WriteString(integer[index : index+3])
	}
	return grouped.String()
}

// join writes integer and fraction digits with the locale's symbols.
func join(integer string, fraction string, locale numberSymbols, grouping bool) string {
	if grouping {
		integer = group(integer, locale)
	}
	if fraction == "" {
		return integer
	}
	return integer + locale.decimal + fraction
}
