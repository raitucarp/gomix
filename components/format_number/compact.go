package formatnumber

import "math"

// compactStep is one magnitude of compact notation: numbers from
// 10^exponent up are divided by it and get its suffix. The long suffix
// has a singular and a plural.
type compactStep struct {
	exponent  int
	short     string
	longOne   string
	longOther string
}

// compactSteps are each locale's magnitudes, smallest first. German
// writes thousands in full in short form, as CLDR does; Japanese counts
// in ten thousands.
var compactSteps = map[Locale][]compactStep{
	English: {
		{3, "K", " thousand", " thousand"}, {6, "M", " million", " million"},
		{9, "B", " billion", " billion"}, {12, "T", " trillion", " trillion"},
	},
	BritishEnglish: {
		{3, "K", " thousand", " thousand"}, {6, "M", " million", " million"},
		{9, "B", " billion", " billion"}, {12, "T", " trillion", " trillion"},
	},
	German: {
		{3, "", " Tausend", " Tausend"}, {6, noBreakSpace + "Mio.", " Million", " Millionen"},
		{9, noBreakSpace + "Mrd.", " Milliarde", " Milliarden"}, {12, noBreakSpace + "Bio.", " Billion", " Billionen"},
	},
	French: {
		{3, noBreakSpace + "k", " mille", " mille"}, {6, noBreakSpace + "M", " million", " millions"},
		{9, noBreakSpace + "Md", " milliard", " milliards"}, {12, noBreakSpace + "Bn", " billion", " billions"},
	},
	Spanish: {
		{3, noBreakSpace + "mil", " mil", " mil"}, {6, noBreakSpace + "M", " millón", " millones"},
		{9, noBreakSpace + "mil" + noBreakSpace + "M", " mil millones", " mil millones"}, {12, noBreakSpace + "B", " billón", " billones"},
	},
	BrazilianPortuguese: {
		{3, noBreakSpace + "mil", " mil", " mil"}, {6, noBreakSpace + "mi", " milhão", " milhões"},
		{9, noBreakSpace + "bi", " bilhão", " bilhões"}, {12, noBreakSpace + "tri", " trilhão", " trilhões"},
	},
	Japanese: {
		{4, "万", "万", "万"}, {8, "億", "億", "億"}, {12, "兆", "兆", "兆"},
	},
	Indonesian: {
		{3, noBreakSpace + "rb", " ribu", " ribu"}, {6, noBreakSpace + "jt", " juta", " juta"},
		{9, noBreakSpace + "M", " miliar", " miliar"}, {12, noBreakSpace + "T", " triliun", " triliun"},
	},
}

// compactStepOf returns the largest of steps whose magnitude value
// reaches, or false when value is below them all.
func compactStepOf(value float64, steps []compactStep) (compactStep, bool) {
	var found compactStep
	reached := false
	for _, step := range steps {
		if value >= math.Pow10(step.exponent) {
			found, reached = step, true
		}
	}
	return found, reached
}

// compactSuffix is the suffix of step for a number written as digits.
func compactSuffix(step compactStep, display CompactDisplay, one bool) string {
	switch {
	case display != CompactDisplayLong:
		return step.short
	case one:
		return step.longOne
	}
	return step.longOther
}
