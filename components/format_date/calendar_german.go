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
	relative: map[timeUnit]relativeUnit{
		unitSecond: {"in {0} Sekunde", "in {0} Sekunden", "vor {0} Sekunde", "vor {0} Sekunden", "", "jetzt", ""},
		unitMinute: {"in {0} Minute", "in {0} Minuten", "vor {0} Minute", "vor {0} Minuten", "", "in dieser Minute", ""},
		unitHour:   {"in {0} Stunde", "in {0} Stunden", "vor {0} Stunde", "vor {0} Stunden", "", "in dieser Stunde", ""},
		unitDay:    {"in {0} Tag", "in {0} Tagen", "vor {0} Tag", "vor {0} Tagen", "gestern", "heute", "morgen"},
		unitWeek:   {"in {0} Woche", "in {0} Wochen", "vor {0} Woche", "vor {0} Wochen", "letzte Woche", "diese Woche", "nächste Woche"},
		unitMonth:  {"in {0} Monat", "in {0} Monaten", "vor {0} Monat", "vor {0} Monaten", "letzten Monat", "diesen Monat", "nächsten Monat"},
		unitYear:   {"in {0} Jahr", "in {0} Jahren", "vor {0} Jahr", "vor {0} Jahren", "letztes Jahr", "dieses Jahr", "nächstes Jahr"},
	},
	one: exactlyOne,
}
