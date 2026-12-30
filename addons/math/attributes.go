package math

// formulaAttribute marks an element whose text is a TeX formula; its value
// says how the formula is set.
const formulaAttribute = "data-math"

// How a formula is set: in the line of text, or on a line of its own.
const (
	inlineDisplay = "inline"
	blockDisplay  = "block"
)

// labelAttribute is the name screen readers give a formula, in place of
// reading the mathematics.
const labelAttribute = "aria-label"
