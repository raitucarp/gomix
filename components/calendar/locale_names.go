package calendar

import "time"

// MonthTitle writes the title of the month month falls in, as the
// calendar heads it: March 2026, or 2026年3月 in Japanese.
func (locale Locale) MonthTitle(month time.Time) string {
	return locale.heading(month)
}

// DayName writes day in full, as assistive technology reads a day of the
// calendar: Thursday, 5 March 2026.
func (locale Locale) DayName(day time.Time) string {
	return locale.label(day)
}
