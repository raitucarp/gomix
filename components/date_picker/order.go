package datepicker

// Order is the order of the day, month and year in the date inputs.
type Order string

const (
	// MonthDayYear reads 03/05/2026, as in the United States.
	MonthDayYear Order = "month-day-year"
	// DayMonthYear reads 05/03/2026, as in most of the world.
	DayMonthYear Order = "day-month-year"
	// YearMonthDay reads 2026-03-05, as in ISO 8601 and East Asia.
	YearMonthDay Order = "year-month-day"
)
