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
	relative: map[timeUnit]relativeUnit{
		unitSecond: {"dalam {0} detik", "dalam {0} detik", "{0} detik yang lalu", "{0} detik yang lalu", "", "sekarang", ""},
		unitMinute: {"dalam {0} menit", "dalam {0} menit", "{0} menit yang lalu", "{0} menit yang lalu", "", "menit ini", ""},
		unitHour:   {"dalam {0} jam", "dalam {0} jam", "{0} jam yang lalu", "{0} jam yang lalu", "", "jam ini", ""},
		unitDay:    {"dalam {0} hari", "dalam {0} hari", "{0} hari yang lalu", "{0} hari yang lalu", "kemarin", "hari ini", "besok"},
		unitWeek:   {"dalam {0} minggu", "dalam {0} minggu", "{0} minggu yang lalu", "{0} minggu yang lalu", "minggu lalu", "minggu ini", "minggu depan"},
		unitMonth:  {"dalam {0} bulan", "dalam {0} bulan", "{0} bulan yang lalu", "{0} bulan yang lalu", "bulan lalu", "bulan ini", "bulan depan"},
		unitYear:   {"dalam {0} tahun", "dalam {0} tahun", "{0} tahun yang lalu", "{0} tahun yang lalu", "tahun lalu", "tahun ini", "tahun depan"},
	},
	one: noPlural,
}
