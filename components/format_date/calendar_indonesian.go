package formatdate

// indonesianCalendar is how Indonesian writes dates.
var indonesianCalendar = calendar{
	months:      [12]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"},
	monthsShort: [12]string{"Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"},
	weekdays:    [7]string{"Minggu", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu"},
	dayPeriods:  [2]string{"AM", "PM"},
	dates: map[DateStyle]string{
		DateStyleFull:   "EEEE, d MMMM y",
		DateStyleLong:   "d MMMM y",
		DateStyleMedium: "d MMM y",
		DateStyleShort:  "dd/MM/yy",
	},
	times: map[TimeStyle]string{
		TimeStyleShort:  "HH.mm",
		TimeStyleMedium: "HH.mm.ss",
		TimeStyleLong:   "HH.mm.ss z",
	},
	joinLong:  "{1} pukul {0}",
	joinShort: "{1}, {0}",
}
