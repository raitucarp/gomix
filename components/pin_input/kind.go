package pin_input

// Type is the kind of character a cell accepts.
type Type string

const (
	// Numeric accepts digits and shows a numeric keyboard on phones.
	Numeric Type = "numeric"
	// Alphabetic accepts letters.
	Alphabetic Type = "alphabetic"
	// Alphanumeric accepts letters and digits.
	Alphanumeric Type = "alphanumeric"
)

// patterns are the characters each type accepts, as an HTML pattern.
var patterns = map[Type]string{
	Numeric:      "[0-9]",
	Alphabetic:   "[A-Za-z]",
	Alphanumeric: "[A-Za-z0-9]",
}
