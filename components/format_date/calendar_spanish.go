package formatdate

// spanishCalendar is how Spanish writes dates.
var spanishCalendar = calendar{
	months:      [12]string{"enero", "febrero", "marzo", "abril", "mayo", "junio", "julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre"},
	monthsShort: [12]string{"ene", "feb", "mar", "abr", "may", "jun", "jul", "ago", "sept", "oct", "nov", "dic"},
	weekdays:    [7]string{"domingo", "lunes", "martes", "miércoles", "jueves", "viernes", "sábado"},
	dayPeriods:  [2]string{"a.\u00a0m.", "p.\u00a0m."},
	dates: map[DateStyle]string{
		DateStyleFull:   "EEEE, d 'de' MMMM 'de' y",
		DateStyleLong:   "d 'de' MMMM 'de' y",
		DateStyleMedium: "d MMM y",
		DateStyleShort:  "d/M/yy",
	},
	times: map[TimeStyle]string{
		TimeStyleShort:  "H:mm",
		TimeStyleMedium: "H:mm:ss",
		TimeStyleLong:   "H:mm:ss z",
	},
	joinLong:  "{1}, {0}",
	joinShort: "{1}, {0}",
}
