package formatdate

// germanCalendar is how German writes dates.
var germanCalendar = calendar{
	months:      [12]string{"Januar", "Februar", "März", "April", "Mai", "Juni", "Juli", "August", "September", "Oktober", "November", "Dezember"},
	monthsShort: [12]string{"Jan.", "Feb.", "März", "Apr.", "Mai", "Juni", "Juli", "Aug.", "Sept.", "Okt.", "Nov.", "Dez."},
	weekdays:    [7]string{"Sonntag", "Montag", "Dienstag", "Mittwoch", "Donnerstag", "Freitag", "Samstag"},
	dayPeriods:  [2]string{"AM", "PM"},
	dates: map[DateStyle]string{
		DateStyleFull:   "EEEE, d. MMMM y",
		DateStyleLong:   "d. MMMM y",
		DateStyleMedium: "dd.MM.y",
		DateStyleShort:  "dd.MM.yy",
	},
	times: map[TimeStyle]string{
		TimeStyleShort:  "HH:mm",
		TimeStyleMedium: "HH:mm:ss",
		TimeStyleLong:   "HH:mm:ss z",
	},
	joinLong:  "{1} um {0}",
	joinShort: "{1}, {0}",
}
