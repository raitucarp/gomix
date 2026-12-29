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
	relative: map[timeUnit]relativeUnit{
		unitSecond: {"em {0} segundo", "em {0} segundos", "há {0} segundo", "há {0} segundos", "", "agora", ""},
		unitMinute: {"em {0} minuto", "em {0} minutos", "há {0} minuto", "há {0} minutos", "", "este minuto", ""},
		unitHour:   {"em {0} hora", "em {0} horas", "há {0} hora", "há {0} horas", "", "esta hora", ""},
		unitDay:    {"em {0} dia", "em {0} dias", "há {0} dia", "há {0} dias", "ontem", "hoje", "amanhã"},
		unitWeek:   {"em {0} semana", "em {0} semanas", "há {0} semana", "há {0} semanas", "semana passada", "esta semana", "próxima semana"},
		unitMonth:  {"em {0} mês", "em {0} meses", "há {0} mês", "há {0} meses", "mês passado", "este mês", "próximo mês"},
		unitYear:   {"em {0} ano", "em {0} anos", "há {0} ano", "há {0} anos", "ano passado", "este ano", "próximo ano"},
	},
	one: belowTwo,
}
