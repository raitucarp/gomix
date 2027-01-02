package styles

import (
	"fmt"

	"github.com/raitucarp/gomix/value"
)

// The filter functions the filter and backdrop filter utilities write.

// themeBlurOf writes a blur of a size of the theme, such as sm.
func themeBlurOf(size string) func(s *Style) string {
	return func(s *Style) string {
		return fmt.Sprintf("blur(%s)", s.theme.UseVarKey(themeBlur, size))
	}
}

// amountFilter writes a filter function of an amount: a plain number is a
// percentage, brightness(50%), and a value is written as it is. Anything
// else leaves the function out.
func amountFilter(function string, amount any) string {
	switch typed := amount.(type) {
	case int, float32, float64:
		return fmt.Sprintf("%s(%v%%)", function, typed)
	case value.Value:
		return fmt.Sprintf("%s(%s)", function, typed.Value())
	}
	return filterFunctionNotSet
}

// fullAmountFilter writes a filter function of an optional amount, the
// whole of it, 100%, when none is given, as Grayscale() is grayscale(100%).
func fullAmountFilter(function string, amount []any) string {
	if len(amount) == 0 {
		return function + "(100%)"
	}
	return amountFilter(function, amount[0])
}
