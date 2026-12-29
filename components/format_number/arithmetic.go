package formatnumber

import (
	"math"
	"strconv"
	"strings"
)

// isZero reports whether integer and fraction digits write zero.
func isZero(integer string, fraction string) bool {
	return strings.Trim(integer, "0") == "" && strings.Trim(fraction, "0") == ""
}

// parseInteger reads a string of integer digits.
func parseInteger(integer string) float64 {
	value, _ := strconv.ParseFloat(integer, 64)
	return value
}

// pow10 is 10^exponent when applies, else 1.
func pow10(exponent int, applies bool) float64 {
	if !applies {
		return 1
	}
	return math.Pow10(exponent)
}

// floorTo rounds exponent down to a multiple of step.
func floorTo(exponent int, step int) int {
	return int(math.Floor(float64(exponent)/float64(step))) * step
}

// itoa writes an integer.
func itoa(value int) string { return strconv.Itoa(value) }
