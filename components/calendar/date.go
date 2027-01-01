package calendar

import (
	"strconv"
	"time"
)

// isoLayout formats dates as ISO 8601 calendar dates, as forms and the
// behaviour exchange them.
const isoLayout = "2006-01-02"

// monthLayout formats a month as an ISO 8601 year and month, as the
// behaviour takes the month it shows.
const monthLayout = "2006-01"

// day drops the time of day and the time zone from t, keeping its
// calendar date, so dates compare by day.
func day(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// iso formats a date as an ISO 8601 calendar date.
func iso(t time.Time) string { return t.Format(isoLayout) }

// decimal formats a number in decimal.
func decimal(number int) string { return strconv.Itoa(number) }

// gridStart is the first day of the six weeks shown for month: the last
// firstDay on or before the month's first day.
func gridStart(month time.Time, firstDay time.Weekday) time.Time {
	first := time.Date(month.Year(), month.Month(), 1, 0, 0, 0, 0, time.UTC)
	offset := (int(first.Weekday()) - int(firstDay) + 7) % 7
	return first.AddDate(0, 0, -offset)
}
