package calendar

import "time"

// Locale names the months and weekdays a calendar shows, and the day its
// weeks start on. Weekdays count from Sunday, as in Go's time package.
type Locale struct {
	// Months are the month names, January first.
	Months [12]string
	// Weekdays are the weekday names, Sunday first, read out by assistive
	// technology.
	Weekdays [7]string
	// ShortWeekdays head the grid's columns, Sunday first.
	ShortWeekdays [7]string
	// FirstDayOfWeek is the day each week row starts on.
	FirstDayOfWeek time.Weekday
}

// English names the months and weekdays with Go's time package, and starts
// weeks on Sunday.
var English = englishLocale()

func englishLocale() Locale {
	var locale Locale
	for month := range 12 {
		locale.Months[month] = time.Month(month + 1).String()
	}
	for day := range 7 {
		name := time.Weekday(day).String()
		locale.Weekdays[day] = name
		locale.ShortWeekdays[day] = name[:2]
	}
	return locale
}

// Indonesian names the months and weekdays in Indonesian, and starts weeks
// on Monday.
var Indonesian = Locale{
	Months:         [12]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"},
	Weekdays:       [7]string{"Minggu", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu"},
	ShortWeekdays:  [7]string{"Min", "Sen", "Sel", "Rab", "Kam", "Jum", "Sab"},
	FirstDayOfWeek: time.Monday,
}

// German names the months and weekdays in German, and starts weeks on
// Monday.
var German = Locale{
	Months:         [12]string{"Januar", "Februar", "März", "April", "Mai", "Juni", "Juli", "August", "September", "Oktober", "November", "Dezember"},
	Weekdays:       [7]string{"Sonntag", "Montag", "Dienstag", "Mittwoch", "Donnerstag", "Freitag", "Samstag"},
	ShortWeekdays:  [7]string{"So", "Mo", "Di", "Mi", "Do", "Fr", "Sa"},
	FirstDayOfWeek: time.Monday,
}

// French names the months and weekdays in French, and starts weeks on
// Monday.
var French = Locale{
	Months:         [12]string{"janvier", "février", "mars", "avril", "mai", "juin", "juillet", "août", "septembre", "octobre", "novembre", "décembre"},
	Weekdays:       [7]string{"dimanche", "lundi", "mardi", "mercredi", "jeudi", "vendredi", "samedi"},
	ShortWeekdays:  [7]string{"di", "lu", "ma", "me", "je", "ve", "sa"},
	FirstDayOfWeek: time.Monday,
}

// Spanish names the months and weekdays in Spanish, and starts weeks on
// Monday.
var Spanish = Locale{
	Months:         [12]string{"enero", "febrero", "marzo", "abril", "mayo", "junio", "julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre"},
	Weekdays:       [7]string{"domingo", "lunes", "martes", "miércoles", "jueves", "viernes", "sábado"},
	ShortWeekdays:  [7]string{"do", "lu", "ma", "mi", "ju", "vi", "sá"},
	FirstDayOfWeek: time.Monday,
}

// Japanese names the months and weekdays in Japanese, and starts weeks on
// Sunday.
var Japanese = Locale{
	Months:         [12]string{"1月", "2月", "3月", "4月", "5月", "6月", "7月", "8月", "9月", "10月", "11月", "12月"},
	Weekdays:       [7]string{"日曜日", "月曜日", "火曜日", "水曜日", "木曜日", "金曜日", "土曜日"},
	ShortWeekdays:  [7]string{"日", "月", "火", "水", "木", "金", "土"},
	FirstDayOfWeek: time.Sunday,
}

// label is a day's accessible name, such as "Thursday, 5 March 2026".
func (locale Locale) label(day time.Time) string {
	return locale.Weekdays[day.Weekday()] + ", " + decimal(day.Day()) + " " + locale.Months[day.Month()-1] + " " + decimal(day.Year())
}

// heading is a month's title, such as "March 2026".
func (locale Locale) heading(month time.Time) string {
	return locale.Months[month.Month()-1] + " " + decimal(month.Year())
}
