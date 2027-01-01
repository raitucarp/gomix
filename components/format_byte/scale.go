package formatbyte

import formatnumber "github.com/raitucarp/gomix/components/format_number"

// decimalUnits are the units of the decimal system, by power of 1000, as
// FormatNumber knows them.
var decimalUnits = map[Unit][]formatnumber.Unit{
	UnitByte: {formatnumber.Byte, formatnumber.Kilobyte, formatnumber.Megabyte, formatnumber.Gigabyte, formatnumber.Terabyte, formatnumber.Petabyte},
	UnitBit:  {formatnumber.Bit, formatnumber.Kilobit, formatnumber.Megabit, formatnumber.Gigabit, formatnumber.Terabit},
}

// binaryLabel is how one unit of the binary system is written.
type binaryLabel struct {
	symbol    string
	longOne   string
	longOther string
}

// binaryUnits are the units of the binary system, by power of 1024 from
// 1024 up. Their long names are English.
var binaryUnits = map[Unit][]binaryLabel{
	UnitByte: {
		{"KiB", "kibibyte", "kibibytes"}, {"MiB", "mebibyte", "mebibytes"}, {"GiB", "gibibyte", "gibibytes"},
		{"TiB", "tebibyte", "tebibytes"}, {"PiB", "pebibyte", "pebibytes"},
	},
	UnitBit: {
		{"Kibit", "kibibit", "kibibits"}, {"Mibit", "mebibit", "mebibits"}, {"Gibit", "gibibit", "gibibits"},
		{"Tibit", "tebibit", "tebibits"},
	},
}

// scaled is a size divided down to the largest unit it reaches.
type scaled struct {
	value float64
	// power is how many times the size was divided by the base.
	power int
}

// scale divides value by base while it reaches base, up to the largest
// of units units. A value that rounds up to the base at two fraction
// digits moves to the next unit, so 999,999 bytes are 1 MB, not 1000 kB.
func scale(value float64, base float64, units int) scaled {
	result := scaled{value: value}
	for result.power < units-1 && (result.value >= base || roundsToBase(result.value, base)) {
		result.value /= base
		result.power++
	}
	return result
}

// roundsToBase reports whether value shows as base at two fraction
// digits.
func roundsToBase(value float64, base float64) bool {
	return value < base && value >= base-0.005
}
