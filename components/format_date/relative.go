package formatdate

import (
	formatnumber "github.com/raitucarp/gomix/components/format_number"
	"math"
	"strings"
	"time"
)

// relativeSpan is how far a moment is from now, in the unit that suits
// the distance, rounded: -3 days, 2 weeks.
type relativeSpan struct {
	unit  timeUnit
	count int64
}

// The lengths of the relative units, in seconds; months and years are
// their averages in the Gregorian calendar.
const (
	secondsPerMinute = 60
	secondsPerHour   = 60 * secondsPerMinute
	secondsPerDay    = 24 * secondsPerHour
	secondsPerWeek   = 7 * secondsPerDay
	secondsPerMonth  = 30.436875 * secondsPerDay
	secondsPerYear   = 365.2425 * secondsPerDay
)

// spanBetween is how far moment is from base, in the largest unit that
// keeps the count meaningful.
func spanBetween(moment time.Time, base time.Time) relativeSpan {
	seconds := moment.Sub(base).Seconds()
	distance := math.Abs(seconds)
	in := func(unit timeUnit, length float64) relativeSpan {
		return relativeSpan{unit: unit, count: int64(math.Round(seconds / length))}
	}
	switch {
	case distance < secondsPerMinute:
		return in(unitSecond, 1)
	case distance < secondsPerHour:
		return in(unitMinute, secondsPerMinute)
	case distance < secondsPerDay:
		return in(unitHour, secondsPerHour)
	case distance < secondsPerWeek:
		return in(unitDay, secondsPerDay)
	case distance < secondsPerMonth:
		return in(unitWeek, secondsPerWeek)
	case distance < secondsPerYear:
		if span := in(unitMonth, secondsPerMonth); span.count > -12 && span.count < 12 {
			return span
		}
	}
	return in(unitYear, secondsPerYear)
}

// writeRelative writes span as locale does: with a word where numeric
// allows and the language has one, else as a count in the form its plural
// rules choose, in the digits of the language.
func writeRelative(span relativeSpan, numeric Numeric, locale Locale) string {
	relative := relativeOf(locale)
	unit := relative.units[span.unit]
	if numeric != NumericAlways {
		if word, found := unit.words[span.count]; found {
			return word
		}
	}
	count := span.count
	forms := unit.future
	if count < 0 {
		count = -count
		forms = unit.past
	}
	number := formatnumber.Root(float64(count)).Locale(formatnumber.Locale(locale)).String()
	number = calendarOf(Locale(relative.language)).calendar.transliterate(number)
	return strings.Replace(forms.forCount(relative.language, count), "{0}", number, 1)
}
