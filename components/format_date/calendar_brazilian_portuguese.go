package formatdate

// brazilianPortugueseCalendar is how Brazilian Portuguese writes dates.
var brazilianPortugueseCalendar = calendar{
	months:      [12]string{"janeiro", "fevereiro", "março", "abril", "maio", "junho", "julho", "agosto", "setembro", "outubro", "novembro", "dezembro"},
	monthsShort: [12]string{"jan.", "fev.", "mar.", "abr.", "mai.", "jun.", "jul.", "ago.", "set.", "out.", "nov.", "dez."},
	weekdays:    [7]string{"domingo", "segunda-feira", "terça-feira", "quarta-feira", "quinta-feira", "sexta-feira", "sábado"},
	dayPeriods:  [2]string{"AM", "PM"},
	dates: map[DateStyle]string{
		DateStyleFull:   "EEEE, d 'de' MMMM 'de' y",
		DateStyleLong:   "d 'de' MMMM 'de' y",
		DateStyleMedium: "d 'de' MMM 'de' y",
		DateStyleShort:  "dd/MM/y",
	},
	times: map[TimeStyle]string{
		TimeStyleShort:  "HH:mm",
		TimeStyleMedium: "HH:mm:ss",
		TimeStyleLong:   "HH:mm:ss z",
	},
	joinLong:  "{1} às {0}",
	joinShort: "{1}, {0}",
}
