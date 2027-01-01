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

// writeRelative writes span in locale: with a word where numeric allows
// and the locale has one, else as a count.
func writeRelative(span relativeSpan, numeric Numeric, locale Locale, words calendar) string {
	unit := words.relative[span.unit]
	if numeric != NumericAlways {
		word := map[int64]string{-1: unit.previous, 0: unit.current, 1: unit.next}[span.count]
		if word != "" {
			return word
		}
	}
	count := span.count
	if count < 0 {
		count = -count
	}
	number := formatnumber.Root(float64(count)).Locale(formatnumber.Locale(locale)).String()
	pattern := unit.futureOther
	switch {
	case span.count < 0 && words.one(count):
		pattern = unit.pastOne
	case span.count < 0:
		pattern = unit.pastOther
	case words.one(count):
		pattern = unit.futureOne
	}
	return strings.Replace(pattern, "{0}", number, 1)
}
