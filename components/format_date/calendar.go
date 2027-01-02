package formatdate

// calendar is how a language writes dates and times: the Unicode CLDR's
// Gregorian calendar data for the language.
type calendar struct {
	// months are the month names as a date writes them, such as марта in
	// Russian; standaloneMonths as they stand alone, such as март.
	months           monthNames
	standaloneMonths monthNames
	// weekdays and standaloneWeekdays are the weekday names in the same
	// two contexts.
	weekdays           weekdayNames
	standaloneWeekdays weekdayNames
	// dayPeriods are the abbreviated names of the morning and the
	// afternoon, as AM and PM in English.
	dayPeriods [2]string
	// noon and flexibleDayPeriods name the periods of the day in a
	// pattern's B field, where the language's patterns have one.
	noon               string
	flexibleDayPeriods []flexibleDayPeriod
	eras               eraNames
	// dates and times are CLDR patterns for each style.
	dates map[DateStyle]string
	times map[TimeStyle]string
	// joins join a date with a time, by the date's style; {1} is the date
	// and {0} the time.
	joins map[DateStyle]string
	// digits are the digits of the language's default numbering system,
	// zero first: 0123456789, or ০১২৩৪৫৬৭৮৯ in Bengali.
	digits string
}
