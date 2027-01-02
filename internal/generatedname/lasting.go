package generatedname

import "strings"

// Lasting returns text with every name in it written with the number it
// was declared with, led by a zero: for what renders outside a page, a
// fragment or a message swapped into one, which must not take a name the
// page already gives one of its own. Names the program declared before
// the page rendered read the same in both.
func Lasting(text string) string {
	return rewrite(text, writeLasting)
}

// writeLasting writes the name declared with number as Lasting writes it.
func writeLasting(result *strings.Builder, number int64) {
	result.WriteByte('0')
	writeNumber(result, number)
}
