package formatdate

// britishEnglishCalendar is how British English writes dates: day first,
// in a 24-hour clock.
var britishEnglishCalendar = calendar{
	months:      englishCalendar.months,
	monthsShort: [12]string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sept", "Oct", "Nov", "Dec"},
	weekdays:    englishCalendar.weekdays,
	dayPeriods:  [2]string{"am", "pm"},
	dates: map[DateStyle]string{
		DateStyleFull:   "EEEE d MMMM y",
		DateStyleLong:   "d MMMM y",
		DateStyleMedium: "d MMM y",
		DateStyleShort:  "dd/MM/y",
	},
	times: map[TimeStyle]string{
		TimeStyleShort:  "HH:mm",
		TimeStyleMedium: "HH:mm:ss",
		TimeStyleLong:   "HH:mm:ss z",
	},
	joinLong:  "{1} at {0}",
	joinShort: "{1}, {0}",
	relative:  englishRelative,
	one:       exactlyOne,
}
