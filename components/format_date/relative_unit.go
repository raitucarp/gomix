package formatdate

// timeUnit is a unit of Intl.RelativeTimeFormat.
type timeUnit string

const (
	unitSecond timeUnit = "second"
	unitMinute timeUnit = "minute"
	unitHour   timeUnit = "hour"
	unitDay    timeUnit = "day"
	unitWeek   timeUnit = "week"
	unitMonth  timeUnit = "month"
	unitYear   timeUnit = "year"
)

// relativeUnit is how a locale writes a time some units away. The
// patterns hold the count as {0}; previous, current and next are the
// words for one unit ago, this unit and one unit ahead, where the locale
// has them.
type relativeUnit struct {
	futureOne   string
	futureOther string
	pastOne     string
	pastOther   string
	previous    string
	current     string
	next        string
}
