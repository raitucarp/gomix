package formatbyte

import (
	formatnumber "github.com/raitucarp/gomix/components/format_number"
	"math"
)

// writtenSize is a size scaled to its unit, ready to be written by the
// server or, with the same numbers, by the browser.
type writtenSize struct {
	locale                formatnumber.Locale
	value                 float64
	maximumFractionDigits int
	unitDisplay           UnitDisplay
	// unit is the unit FormatNumber and Intl write, or empty for a
	// binary unit, written as label after the number.
	unit      formatnumber.Unit
	label     string
	separator string
}

// written scales the size and chooses how its unit is written.
func (size *RootComponent) written() writtenSize {
	base, units := 1000.0, len(decimalUnits[size.unit])
	if size.unitSystem == UnitSystemBinary {
		base, units = 1024, len(binaryUnits[size.unit])+1
	}
	result := scale(math.Abs(size.value), base, units)
	written := writtenSize{
		locale:                formatnumber.Locale(size.locale),
		value:                 math.Copysign(result.value, size.value),
		maximumFractionDigits: size.maximumFractionDigits,
		unitDisplay:           size.unitDisplay,
	}
	if size.unitSystem != UnitSystemBinary || result.power == 0 {
		written.unit = decimalUnits[size.unit][result.power]
		return written
	}

	label := binaryUnits[size.unit][result.power-1]
	written.label, written.separator = label.symbol, " "
	switch size.unitDisplay {
	case UnitDisplayNarrow:
		written.separator = ""
	case UnitDisplayLong:
		written.label = label.longOther
		if written.number() == "1" {
			written.label = label.longOne
		}
	}
	return written
}

// number writes the scaled value alone.
func (written writtenSize) number() string {
	return formatnumber.Root(written.value).
		Locale(written.locale).
		MaximumFractionDigits(written.maximumFractionDigits).
		String()
}

// text writes the scaled value with its unit.
func (written writtenSize) text() string {
	if written.unit == "" {
		return written.number() + written.separator + written.label
	}
	return formatnumber.Root(written.value).
		Locale(written.locale).
		MaximumFractionDigits(written.maximumFractionDigits).
		Unit(written.unit).
		UnitDisplay(formatnumber.UnitDisplay(written.unitDisplay)).
		String()
}
