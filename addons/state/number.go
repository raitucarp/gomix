package state

import "strconv"

// NumberValue is a number a component holds.
type NumberValue struct {
	place
	initial float64
}

// Number declares a number called name, starting at initial.
func Number(name string, initial float64) *NumberValue {
	return &NumberValue{place: newPlace(name), initial: initial}
}

// AcrossPage puts the number in the page-wide store.
func (number *NumberValue) AcrossPage() *NumberValue {
	number.pageWide = true
	return number
}

// Add adds amount to the number.
func (number *NumberValue) Add(amount float64) Change {
	return Change{command: "increment " + number.expression() + " by " + formatNumber(amount)}
}

// Subtract takes amount from the number.
func (number *NumberValue) Subtract(amount float64) Change {
	return Change{command: "decrement " + number.expression() + " by " + formatNumber(amount)}
}

// Set makes the number to.
func (number *NumberValue) Set(to float64) Change { return number.set(formatNumber(to)) }

// Reset brings the number back to where it started.
func (number *NumberValue) Reset() Change { return number.Set(number.initial) }

func (number *NumberValue) start() string   { return number.starting(formatNumber(number.initial)) }
func (number *NumberValue) display() string { return formatNumber(number.initial) }

// formatNumber writes a number as briefly as it can be read back: 3, not
// 3.000000.
func formatNumber(number float64) string {
	return strconv.FormatFloat(number, 'f', -1, 64)
}
