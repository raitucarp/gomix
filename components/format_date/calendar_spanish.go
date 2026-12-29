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
	relative: map[timeUnit]relativeUnit{
		unitSecond: {"dentro de {0} segundo", "dentro de {0} segundos", "hace {0} segundo", "hace {0} segundos", "", "ahora", ""},
		unitMinute: {"dentro de {0} minuto", "dentro de {0} minutos", "hace {0} minuto", "hace {0} minutos", "", "este minuto", ""},
		unitHour:   {"dentro de {0} hora", "dentro de {0} horas", "hace {0} hora", "hace {0} horas", "", "esta hora", ""},
		unitDay:    {"dentro de {0} día", "dentro de {0} días", "hace {0} día", "hace {0} días", "ayer", "hoy", "mañana"},
		unitWeek:   {"dentro de {0} semana", "dentro de {0} semanas", "hace {0} semana", "hace {0} semanas", "la semana pasada", "esta semana", "la próxima semana"},
		unitMonth:  {"dentro de {0} mes", "dentro de {0} meses", "hace {0} mes", "hace {0} meses", "el mes pasado", "este mes", "el próximo mes"},
		unitYear:   {"dentro de {0} año", "dentro de {0} años", "hace {0} año", "hace {0} años", "el año pasado", "este año", "el próximo año"},
	},
	one: exactlyOne,
}
