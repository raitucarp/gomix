package formatdate

// monthNames are the month names in each width, January first: January,
// Jan and J in English.
type monthNames struct {
	wide, abbreviated, narrow [12]string
}

// weekdayNames are the weekday names in each width, Sunday first:
// Sunday, Sun, Su and S in English.
type weekdayNames struct {
	wide, abbreviated, short, narrow [7]string
}

// eraNames are the names of the era before the common era and of the
// common era, in each width: Before Christ and Anno Domini, BC and AD, B
// and A in English.
type eraNames struct {
	wide, abbreviated, narrow [2]string
}

// flexibleDayPeriod is a period of the day, such as 下午 in Traditional
// Chinese, from a minute of the day until another; a period that runs
// past midnight starts after it ends.
type flexibleDayPeriod struct {
	name   string
	from   int
	before int
}

// holds reports whether the period holds minute, counted from midnight.
func (period flexibleDayPeriod) holds(minute int) bool {
	if period.from < period.before {
		return minute >= period.from && minute < period.before
	}
	return minute >= period.from || minute < period.before
}
