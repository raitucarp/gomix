package formatdate

// calendar is how a locale writes dates and times: CLDR's Gregorian
// calendar data for the locale.
type calendar struct {
	months      [12]string
	monthsShort [12]string
	// weekdays start on Sunday.
	weekdays   [7]string
	dayPeriods [2]string
	// dates and times are CLDR patterns for each style.
	dates map[DateStyle]string
	times map[TimeStyle]string
	// joinLong joins a full or long date with a time, joinShort a medium
	// or short one; {1} is the date and {0} the time.
	joinLong  string
	joinShort string
	relative  map[timeUnit]relativeUnit
	// one reports whether a count takes the singular.
	one func(count int64) bool
}

// calendars are the calendars of the known locales.
var calendars = map[Locale]calendar{
	English:             englishCalendar,
	BritishEnglish:      britishEnglishCalendar,
	German:              germanCalendar,
	French:              frenchCalendar,
	Spanish:             spanishCalendar,
	BrazilianPortuguese: brazilianPortugueseCalendar,
	Japanese:            japaneseCalendar,
	Indonesian:          indonesianCalendar,
}

// The plural rules of the known locales.
var (
	exactlyOne = func(count int64) bool { return count == 1 }
	belowTwo   = func(count int64) bool { return count == 0 || count == 1 }
	noPlural   = func(count int64) bool { return false }
)
