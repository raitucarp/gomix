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
	relative: map[timeUnit]relativeUnit{
		unitSecond: {"{0} 秒後", "{0} 秒後", "{0} 秒前", "{0} 秒前", "", "今", ""},
		unitMinute: {"{0} 分後", "{0} 分後", "{0} 分前", "{0} 分前", "", "1 分以内", ""},
		unitHour:   {"{0} 時間後", "{0} 時間後", "{0} 時間前", "{0} 時間前", "", "1 時間以内", ""},
		unitDay:    {"{0} 日後", "{0} 日後", "{0} 日前", "{0} 日前", "昨日", "今日", "明日"},
		unitWeek:   {"{0} 週間後", "{0} 週間後", "{0} 週間前", "{0} 週間前", "先週", "今週", "来週"},
		unitMonth:  {"{0} か月後", "{0} か月後", "{0} か月前", "{0} か月前", "先月", "今月", "来月"},
		unitYear:   {"{0} 年後", "{0} 年後", "{0} 年前", "{0} 年前", "昨年", "今年", "来年"},
	},
	one: noPlural,
}
