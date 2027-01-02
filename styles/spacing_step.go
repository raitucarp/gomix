package styles

import (
	"strconv"

	"github.com/raitucarp/gomix/value"
)

// SpacingStep is a step of the spacing scale: a whole number such as 4 or a
// fractional one such as 0.5 or 2.5, as in Tailwind CSS (p-4, p-0.5, p-2.5).
// P(1.5) pads by one and a half steps of --spacing.
type SpacingStep interface {
	~int | ~float32 | ~float64
}

// spacing renders a step of the spacing scale: spacing(2.5) is
// "calc(var(--spacing) * 2.5)".
func spacing[Step SpacingStep](step Step) string {
	return "calc(var(--spacing) * " + formatNumber(step) + ")"
}

// negativeSpacing renders a step of the spacing scale in the opposite
// direction: negativeSpacing(2.5) is "calc(var(--spacing) * -2.5)".
func negativeSpacing[Step SpacingStep](step Step) string {
	return spacing(-step)
}

// formatNumber writes a number the shortest way that reads back the same:
// 4, 2.5 or 0.1, never 4.000000 or 0.10000000149011612.
func formatNumber[Number SpacingStep](number Number) string {
	asFloat := float64(number)
	if float64(float32(asFloat)) == asFloat {
		return strconv.FormatFloat(asFloat, 'f', -1, 32)
	}
	return strconv.FormatFloat(asFloat, 'f', -1, 64)
}

// stepOf formats val if it is a Go number, for utilities that take a step
// of the spacing scale or a CSS value.
func stepOf(val any) (step string, isNumber bool) {
	switch number := val.(type) {
	case int:
		return formatNumber(number), true
	case float32:
		return formatNumber(number), true
	case float64:
		return formatNumber(number), true
	}
	return "", false
}

// spacingOrValue writes a plain number as a step of the spacing scale, as
// Tailwind CSS reads basis-4: Number(4) is "calc(var(--spacing) * 4)". Any
// other value is written as is.
func spacingOrValue(val value.Value) string {
	switch val.(type) {
	case *value.NumberValue[int], *value.NumberValue[float32], *value.NumberValue[float64]:
		return "calc(var(--spacing) * " + val.Value() + ")"
	}
	return val.Value()
}
