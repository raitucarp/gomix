package formatnumber

import "strings"

// Unit is a unit of measurement Intl.NumberFormat knows, such as
// "kilometer" or "kilometer-per-hour".
type Unit string

// The units the server writes.
const (
	Millimeter       Unit = "millimeter"
	Centimeter       Unit = "centimeter"
	Meter            Unit = "meter"
	Kilometer        Unit = "kilometer"
	Inch             Unit = "inch"
	Foot             Unit = "foot"
	Mile             Unit = "mile"
	Gram             Unit = "gram"
	Kilogram         Unit = "kilogram"
	Pound            Unit = "pound"
	Milliliter       Unit = "milliliter"
	Liter            Unit = "liter"
	Celsius          Unit = "celsius"
	Fahrenheit       Unit = "fahrenheit"
	MeterPerSecond   Unit = "meter-per-second"
	KilometerPerHour Unit = "kilometer-per-hour"
	MilePerHour      Unit = "mile-per-hour"
	Percent          Unit = "percent"
	Bit              Unit = "bit"
	Kilobit          Unit = "kilobit"
	Megabit          Unit = "megabit"
	Gigabit          Unit = "gigabit"
	Terabit          Unit = "terabit"
	Byte             Unit = "byte"
	Kilobyte         Unit = "kilobyte"
	Megabyte         Unit = "megabyte"
	Gigabyte         Unit = "gigabyte"
	Terabyte         Unit = "terabyte"
	Petabyte         Unit = "petabyte"
)

// UnitDisplay is how a unit is written: 16 km/h, 16km/h or 16 kilometers
// per hour.
type UnitDisplay string

const (
	UnitDisplayShort  UnitDisplay = "short"
	UnitDisplayNarrow UnitDisplay = "narrow"
	UnitDisplayLong   UnitDisplay = "long"
)

// unitPatterns are how English writes a unit; {0} is the number. The long
// form has a singular and a plural.
type unitPatterns struct {
	short     string
	narrow    string
	longOne   string
	longOther string
}

// units are the patterns of every unit above.
var units = map[Unit]unitPatterns{
	Millimeter:       {"{0} mm", "{0}mm", "{0} millimeter", "{0} millimeters"},
	Centimeter:       {"{0} cm", "{0}cm", "{0} centimeter", "{0} centimeters"},
	Meter:            {"{0} m", "{0}m", "{0} meter", "{0} meters"},
	Kilometer:        {"{0} km", "{0}km", "{0} kilometer", "{0} kilometers"},
	Inch:             {"{0} in", "{0}″", "{0} inch", "{0} inches"},
	Foot:             {"{0} ft", "{0}′", "{0} foot", "{0} feet"},
	Mile:             {"{0} mi", "{0}mi", "{0} mile", "{0} miles"},
	Gram:             {"{0} g", "{0}g", "{0} gram", "{0} grams"},
	Kilogram:         {"{0} kg", "{0}kg", "{0} kilogram", "{0} kilograms"},
	Pound:            {"{0} lb", "{0}lb", "{0} pound", "{0} pounds"},
	Milliliter:       {"{0} mL", "{0}mL", "{0} milliliter", "{0} milliliters"},
	Liter:            {"{0} L", "{0}L", "{0} liter", "{0} liters"},
	Celsius:          {"{0}°C", "{0}°C", "{0} degree Celsius", "{0} degrees Celsius"},
	Fahrenheit:       {"{0}°F", "{0}°", "{0} degree Fahrenheit", "{0} degrees Fahrenheit"},
	MeterPerSecond:   {"{0} m/s", "{0}m/s", "{0} meter per second", "{0} meters per second"},
	KilometerPerHour: {"{0} km/h", "{0}km/h", "{0} kilometer per hour", "{0} kilometers per hour"},
	MilePerHour:      {"{0} mph", "{0}mph", "{0} mile per hour", "{0} miles per hour"},
	Percent:          {"{0}%", "{0}%", "{0} percent", "{0} percent"},
	Bit:              {"{0} bit", "{0}bit", "{0} bit", "{0} bits"},
	Kilobit:          {"{0} kb", "{0}kb", "{0} kilobit", "{0} kilobits"},
	Megabit:          {"{0} Mb", "{0}Mb", "{0} megabit", "{0} megabits"},
	Gigabit:          {"{0} Gb", "{0}Gb", "{0} gigabit", "{0} gigabits"},
	Terabit:          {"{0} Tb", "{0}Tb", "{0} terabit", "{0} terabits"},
	Byte:             {"{0} byte", "{0}B", "{0} byte", "{0} bytes"},
	Kilobyte:         {"{0} kB", "{0}kB", "{0} kilobyte", "{0} kilobytes"},
	Megabyte:         {"{0} MB", "{0}MB", "{0} megabyte", "{0} megabytes"},
	Gigabyte:         {"{0} GB", "{0}GB", "{0} gigabyte", "{0} gigabytes"},
	Terabyte:         {"{0} TB", "{0}TB", "{0} terabyte", "{0} terabytes"},
	Petabyte:         {"{0} PB", "{0}PB", "{0} petabyte", "{0} petabytes"},
}

// localUnits are the short forms a locale writes differently from
// English. Locales other than English write long units in their short
// form.
var localUnits = map[Locale]map[Unit]string{
	German: {Byte: "{0} Byte"},
	French: {Byte: "{0} octet", Kilobyte: "{0} ko", Megabyte: "{0} Mo", Gigabyte: "{0} Go", Terabyte: "{0} To", Petabyte: "{0} Po"},
}

// withUnit writes a number with its unit, as locale shows it; one tells
// whether the number takes the singular. A unit the server does not know
// is written after the number, by name.
func withUnit(number string, unit Unit, display UnitDisplay, locale Locale, localSymbols numberSymbols, one bool) string {
	patterns, known := units[unit]
	if !known {
		return number + " " + string(unit)
	}
	pattern := patterns.short
	switch {
	case display == UnitDisplayNarrow:
		pattern = patterns.narrow
	case display == UnitDisplayLong && (locale == English || locale == BritishEnglish):
		pattern = patterns.longOther
		if one {
			pattern = patterns.longOne
		}
	}
	if display == UnitDisplayNarrow {
		return strings.Replace(pattern, "{0}", number, 1)
	}
	if local, found := localUnits[locale][unit]; found {
		pattern = local
	}
	if localSymbols.degreeSpace && (unit == Celsius || unit == Fahrenheit) {
		pattern = strings.Replace(pattern, "{0}", "{0}"+noBreakSpace, 1)
	}
	return strings.Replace(pattern, "{0}", number, 1)
}
