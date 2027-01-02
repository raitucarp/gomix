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
}
