package styles

import "github.com/raitucarp/gomix/value"

// pixelsOf renders a length, taking a plain number as pixels, the way
// Tailwind CSS reads outline-offset-2 or ring-2: Number(2) and Px(2) both
// give "2px". Any other value is written as is.
func pixelsOf(length value.Value) string {
	switch length.(type) {
	case *value.NumberValue[int], *value.NumberValue[float32], *value.NumberValue[float64]:
		return length.Value() + "px"
	}
	return length.Value()
}
