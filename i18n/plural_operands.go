package i18n

// pluralOperands are a number as the Unicode CLDR's plural rules read it.
type pluralOperands struct {
	// integer is the integer digits, the operand i.
	integer int64
	// fractionDigits is how many fraction digits the number shows,
	// trailing zeros too, the operand v: 2 for 1.50.
	fractionDigits int
	// significantFractionDigits is how many fraction digits it shows
	// without trailing zeros, the operand w: 1 for 1.50.
	significantFractionDigits int
	// fraction is the fraction digits as a number, the operand f: 50 for
	// 1.50.
	fraction int64
	// significantFraction is the fraction digits without trailing zeros
	// as a number, the operand t: 5 for 1.50.
	significantFraction int64
	// exponent is the power of ten of a compactly written number, the
	// operand e: 6 for 1.2 million written 1.2M.
	exponent int
}

// wholeNumberOperands are the operands of a whole number, which the rules
// read without its sign.
func wholeNumberOperands(count int) pluralOperands {
	integer := int64(count)
	if integer < 0 {
		integer = -integer
	}
	return pluralOperands{integer: integer}
}

// wholeNumber is the number itself, the operand n, when it has no
// fraction, as 1.0 has none. A number with a fraction is never equal to
// the whole numbers and ranges the rules compare n with, so it is -1
// then, which none of them holds.
func (operands pluralOperands) wholeNumber() int64 {
	if operands.fraction != 0 {
		return -1
	}
	return operands.integer
}
