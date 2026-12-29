package formatnumber

import (
	"math"
	"strings"
)

// format writes value for locale with the chosen options.
func format(value float64, locale Locale, chosen options) string {
	localSymbols := symbols[locale]
	switch {
	case math.IsNaN(value):
		return "NaN"
	case math.IsInf(value, 0):
		return chosen.SignDisplay.sign(value < 0, false) + "∞"
	}
	if chosen.style() == stylePercent {
		value *= 100
	}
	negative := math.Signbit(value)
	digits, zero, one := writeDigits(math.Abs(value), locale, localSymbols, chosen)

	text := digits
	switch chosen.style() {
	case stylePercent:
		text = strings.Replace(localSymbols.percent, "{0}", digits, 1)
	case styleCurrency:
		text = withCurrency(digits, chosen.Currency.label(locale, chosen.CurrencyDisplay), localSymbols)
	case styleUnit:
		display := chosen.UnitDisplay
		if display == "" {
			display = UnitDisplayShort
		}
		text = withUnit(digits, chosen.Unit, display, locale, localSymbols, one)
	}
	return chosen.SignDisplay.sign(negative, zero) + text
}

// writeDigits writes a non-negative value in the chosen notation. It also
// reports whether the value rounds to zero and whether locale reads it as
// singular.
func writeDigits(value float64, locale Locale, localSymbols numberSymbols, chosen options) (digits string, zero bool, one bool) {
	grouping := chosen.UseGrouping == nil || *chosen.UseGrouping
	minimum, maximum := chosen.fractionDigits()

	switch chosen.Notation {
	case NotationCompact:
		return writeCompact(value, locale, localSymbols, chosen, grouping)
	case NotationScientific, NotationEngineering:
		return writeScientific(value, localSymbols, chosen, minimum, maximum), value == 0, false
	}
	integer, fraction := roundFraction(value, minimum, maximum)
	return join(integer, fraction, localSymbols, grouping), isZero(integer, fraction), isOne(locale, integer, fraction)
}

// writeCompact writes value in compact notation: divided by the largest
// magnitude it reaches, rounded to two significant digits (or the chosen
// fraction digits), and followed by the magnitude's suffix.
func writeCompact(value float64, locale Locale, localSymbols numberSymbols, chosen options, grouping bool) (string, bool, bool) {
	steps := compactSteps[locale]
	round := func(scaled float64) (string, string) {
		maximum := significantFractionDigits(scaled)
		if chosen.MaximumFractionDigits != nil {
			maximum = *chosen.MaximumFractionDigits
		}
		minimum := 0
		if chosen.MinimumFractionDigits != nil {
			minimum = min(*chosen.MinimumFractionDigits, maximum)
		}
		return roundFraction(scaled, minimum, maximum)
	}

	step, reached := compactStepOf(value, steps)
	scaled := value
	if reached {
		scaled = value / math.Pow10(step.exponent)
	}
	integer, fraction := round(scaled)
	// Rounding may reach the next magnitude: 999,950 is 1M, not 1000K.
	if next, moved := compactStepOf(parseInteger(integer)*pow10(step.exponent, reached), steps); moved && next.exponent != step.exponent {
		step, reached = next, true
		integer, fraction = round(value / math.Pow10(step.exponent))
	}

	display := chosen.CompactDisplay
	if reached && step.short == "" && display != CompactDisplayLong {
		// The locale writes this magnitude in full in short form.
		integer, fraction = roundFraction(value, 0, 0)
		reached = false
	}
	digits := join(integer, fraction, localSymbols, grouping)
	one := isOne(locale, integer, fraction)
	if reached {
		digits += compactSuffix(step, display, one)
	}
	return digits, isZero(integer, fraction), one
}

// writeScientific writes value as a mantissa between 1 and 10 (or, in
// engineering notation, between 1 and 1000) and a power of ten.
func writeScientific(value float64, localSymbols numberSymbols, chosen options, minimum int, maximum int) string {
	exponent := 0
	if value != 0 {
		exponent = int(math.Floor(math.Log10(value)))
	}
	step := 1
	if chosen.Notation == NotationEngineering {
		step = 3
		exponent = floorTo(exponent, step)
	}
	integer, fraction := roundFraction(value/math.Pow10(exponent), minimum, maximum)
	if parseInteger(integer) >= math.Pow10(step) {
		exponent += step
		integer, fraction = roundFraction(value/math.Pow10(exponent), minimum, maximum)
	}
	return join(integer, fraction, localSymbols, false) + localSymbols.exponent + itoa(exponent)
}
