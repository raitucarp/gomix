package expenses

import "time"

// Month is a calendar month, such as January 2027.
type Month struct {
	Year  int
	Month time.Month
}

// monthLayout writes a month in addresses, such as 2027-01.
const monthLayout = "2006-01"

// MonthOf is the month day falls in.
func MonthOf(day time.Time) Month {
	return Month{Year: day.Year(), Month: day.Month()}
}

// parseMonth reads a month written as in an address, or gives fallback
// when the text is empty or not a month.
func parseMonth(text string, fallback Month) Month {
	day, err := time.Parse(monthLayout, text)
	if err != nil {
		return fallback
	}
	return MonthOf(day)
}

// first is the month's first day.
func (month Month) first() time.Time {
	return time.Date(month.Year, month.Month, 1, 0, 0, 0, 0, time.UTC)
}

// Code is the month as an address writes it.
func (month Month) Code() string { return month.first().Format(monthLayout) }

// Title is the month as a heading writes it, such as January 2027.
func (month Month) Title() string { return month.first().Format("January 2006") }

// Days is the number of days in the month.
func (month Month) Days() int { return month.first().AddDate(0, 1, -1).Day() }

// Previous is the month before.
func (month Month) Previous() Month { return MonthOf(month.first().AddDate(0, -1, 0)) }

// Next is the month after.
func (month Month) Next() Month { return MonthOf(month.first().AddDate(0, 1, 0)) }

// Holds reports whether day falls in the month.
func (month Month) Holds(day time.Time) bool { return MonthOf(day) == month }
