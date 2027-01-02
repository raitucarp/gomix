package formatdate

// japaneseCalendar is how Japanese writes dates.
var japaneseCalendar = calendar{
	months:      [12]string{"1月", "2月", "3月", "4月", "5月", "6月", "7月", "8月", "9月", "10月", "11月", "12月"},
	monthsShort: [12]string{"1月", "2月", "3月", "4月", "5月", "6月", "7月", "8月", "9月", "10月", "11月", "12月"},
	weekdays:    [7]string{"日曜日", "月曜日", "火曜日", "水曜日", "木曜日", "金曜日", "土曜日"},
	dayPeriods:  [2]string{"午前", "午後"},
	dates: map[DateStyle]string{
		DateStyleFull:   "y年M月d日EEEE",
		DateStyleLong:   "y年M月d日",
		DateStyleMedium: "y/MM/dd",
		DateStyleShort:  "y/MM/dd",
	},
	times: map[TimeStyle]string{
		TimeStyleShort:  "H:mm",
		TimeStyleMedium: "H:mm:ss",
		TimeStyleLong:   "H:mm:ss z",
	},
	joinLong:  "{1} {0}",
	joinShort: "{1} {0}",
}
