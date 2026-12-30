package statistic

import (
	"math"
	"strconv"
	"strings"
)

// currencySymbols are the symbols written before amounts in the most used
// currencies; other currencies are written with their code.
var currencySymbols = map[string]string{
	"USD": "$", "EUR": "€", "GBP": "£", "JPY": "¥", "CNY": "¥", "INR": "₹",
	"KRW": "₩", "IDR": "Rp", "BRL": "R$", "CAD": "CA$", "AUD": "A$",
	"NZD": "NZ$", "MXN": "MX$", "PHP": "₱", "VND": "₫", "NGN": "₦",
}

// compactUnits are the suffixes of compact figures, largest first.
var compactUnits = []struct {
	size   float64
	suffix string
}{{1e12, "T"}, {1e9, "B"}, {1e6, "M"}, {1e3, "K"}}

// numberFormat is how a value is written.
type numberFormat struct {
	currency string
	percent  bool
	compact  bool
	decimals int // -1 chooses for the format
}

// format writes number in the format, with thousands separated by commas.
func (format numberFormat) format(number float64) string {
	if format.percent {
		number *= 100
	}
	suffix := ""
	if format.compact {
		for _, unit := range compactUnits {
			if math.Abs(number) >= unit.size {
				number /= unit.size
				suffix = unit.suffix
				break
			}
		}
	}

	decimals := format.decimals
	if decimals < 0 {
		switch {
		case format.compact:
			decimals = 1
		case format.currency != "":
			decimals = 2
		case format.percent:
			decimals = 0
		}
	}
	digits := strconv.FormatFloat(math.Abs(number), 'f', decimals, 64)
	if format.compact && format.decimals < 0 && strings.Contains(digits, ".") {
		digits = strings.TrimRight(strings.TrimRight(digits, "0"), ".")
	}
	written := groupThousands(digits) + suffix

	if format.percent {
		written += "%"
	}
	if format.currency != "" {
		if symbol, known := currencySymbols[format.currency]; known {
			written = symbol + written
		} else {
			written = format.currency + "\u00a0" + written
		}
	}
	if number < 0 && strings.ContainsAny(digits, "123456789") {
		written = "−" + written
	}
	return written
}

// groupThousands puts a comma between each group of three digits of the
// whole part of digits.
func groupThousands(digits string) string {
	whole, fraction, hasFraction := strings.Cut(digits, ".")
	var grouped strings.Builder
	for index, digit := range whole {
		if index > 0 && (len(whole)-index)%3 == 0 {
			grouped.WriteByte(',')
		}
		grouped.WriteRune(digit)
	}
	if hasFraction {
		grouped.WriteString("." + fraction)
	}
	return grouped.String()
}
