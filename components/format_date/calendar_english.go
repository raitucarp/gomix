package formatdate

// englishCalendar is how American English writes dates.
var englishCalendar = calendar{
	months:      [12]string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"},
	monthsShort: [12]string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"},
	weekdays:    [7]string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"},
	dayPeriods:  [2]string{"AM", "PM"},
	dates: map[DateStyle]string{
		DateStyleFull:   "EEEE, MMMM d, y",
		DateStyleLong:   "MMMM d, y",
		DateStyleMedium: "MMM d, y",
		DateStyleShort:  "M/d/yy",
	},
	times: map[TimeStyle]string{
		TimeStyleShort:  "h:mm\u202fa",
		TimeStyleMedium: "h:mm:ss\u202fa",
		TimeStyleLong:   "h:mm:ss\u202fa z",
	},
	joinLong:  "{1} at {0}",
	joinShort: "{1}, {0}",
	relative:  englishRelative,
	one:       exactlyOne,
}

// englishRelative is how English writes relative times.
var englishRelative = map[timeUnit]relativeUnit{
	unitSecond: {"in {0} second", "in {0} seconds", "{0} second ago", "{0} seconds ago", "", "now", ""},
	unitMinute: {"in {0} minute", "in {0} minutes", "{0} minute ago", "{0} minutes ago", "", "this minute", ""},
	unitHour:   {"in {0} hour", "in {0} hours", "{0} hour ago", "{0} hours ago", "", "this hour", ""},
	unitDay:    {"in {0} day", "in {0} days", "{0} day ago", "{0} days ago", "yesterday", "today", "tomorrow"},
	unitWeek:   {"in {0} week", "in {0} weeks", "{0} week ago", "{0} weeks ago", "last week", "this week", "next week"},
	unitMonth:  {"in {0} month", "in {0} months", "{0} month ago", "{0} months ago", "last month", "this month", "next month"},
	unitYear:   {"in {0} year", "in {0} years", "{0} year ago", "{0} years ago", "last year", "this year", "next year"},
}
