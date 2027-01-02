package formatdate

import (
	"strings"
	"time"
)

// absolute writes the date and time in the given styles.
func (date *RootComponent) absolute(dateStyle DateStyle, timeStyle TimeStyle) string {
	words := calendars[resolve(date.locale)]
	moment := date.localMoment()
	datePart, timePart := "", ""
	if pattern, found := words.dates[dateStyle]; found {
		datePart = writePattern(pattern, moment, words)
	}
	if pattern, found := words.times[timeStyle]; found {
		timePart = writePattern(pattern, moment, words)
	}
	switch {
	case datePart == "":
		return timePart
	case timePart == "":
		return datePart
	}
	join := words.joinShort
	if dateStyle == DateStyleFull || dateStyle == DateStyleLong {
		join = words.joinLong
	}
	return strings.NewReplacer("{1}", datePart, "{0}", timePart).Replace(join)
}

// localMoment is the moment in the chosen time zone.
func (date *RootComponent) localMoment() time.Time {
	if date.location != nil {
		return date.moment.In(date.location)
	}
	return date.moment
}

// relativeBase is the moment relative times count from.
func (date *RootComponent) relativeBase() time.Time {
	if date.base != nil {
		return *date.base
	}
	return time.Now()
}

// machineValue is the datetime attribute: the day alone for a date
// without a time, else the full instant.
func (date *RootComponent) machineValue() string {
	moment := date.localMoment()
	if !date.relative && date.timeStyle == TimeStyleNone {
		return moment.Format(time.DateOnly)
	}
	return moment.Format(time.RFC3339)
}

// writtenLocale is the locale the date is written in: the one chosen,
// else English until a page names its language.
func (date *RootComponent) writtenLocale() Locale {
	if date.locale == "" {
		return English
	}
	return date.locale
}
