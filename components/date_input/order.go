package dateinput

// Order is the order of a segmented date input's day, month and year.
type Order string

const (
	// MonthDayYear reads 03/05/2026, as in the United States.
	MonthDayYear Order = "month-day-year"
	// DayMonthYear reads 05/03/2026, as in most of the world.
	DayMonthYear Order = "day-month-year"
	// YearMonthDay reads 2026-03-05, as in ISO 8601 and East Asia.
	YearMonthDay Order = "year-month-day"
)

// segments lists the segment names in order.
func (order Order) segments() []string {
	switch order {
	case DayMonthYear:
		return []string{"day", "month", "year"}
	case YearMonthDay:
		return []string{"year", "month", "day"}
	default:
		return []string{"month", "day", "year"}
	}
}
