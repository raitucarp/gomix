package formatdate

// frenchCalendar is how French writes dates.
var frenchCalendar = calendar{
	months:      [12]string{"janvier", "février", "mars", "avril", "mai", "juin", "juillet", "août", "septembre", "octobre", "novembre", "décembre"},
	monthsShort: [12]string{"janv.", "févr.", "mars", "avr.", "mai", "juin", "juil.", "août", "sept.", "oct.", "nov.", "déc."},
	weekdays:    [7]string{"dimanche", "lundi", "mardi", "mercredi", "jeudi", "vendredi", "samedi"},
	dayPeriods:  [2]string{"AM", "PM"},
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
	joinLong:  "{1} à {0}",
	joinShort: "{1} {0}",
	relative: map[timeUnit]relativeUnit{
		unitSecond: {"dans {0} seconde", "dans {0} secondes", "il y a {0} seconde", "il y a {0} secondes", "", "maintenant", ""},
		unitMinute: {"dans {0} minute", "dans {0} minutes", "il y a {0} minute", "il y a {0} minutes", "", "cette minute-ci", ""},
		unitHour:   {"dans {0} heure", "dans {0} heures", "il y a {0} heure", "il y a {0} heures", "", "cette heure-ci", ""},
		unitDay:    {"dans {0} jour", "dans {0} jours", "il y a {0} jour", "il y a {0} jours", "hier", "aujourd’hui", "demain"},
		unitWeek:   {"dans {0} semaine", "dans {0} semaines", "il y a {0} semaine", "il y a {0} semaines", "la semaine dernière", "cette semaine", "la semaine prochaine"},
		unitMonth:  {"dans {0} mois", "dans {0} mois", "il y a {0} mois", "il y a {0} mois", "le mois dernier", "ce mois-ci", "le mois prochain"},
		unitYear:   {"dans {0} an", "dans {0} ans", "il y a {0} an", "il y a {0} ans", "l’année dernière", "cette année", "l’année prochaine"},
	},
	one: belowTwo,
}
