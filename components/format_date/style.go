package formatdate

// DateStyle is how much of the date is written.
type DateStyle string

const (
	// DateStyleFull writes the weekday and the month's name:
	// Tuesday, December 29, 2026.
	DateStyleFull DateStyle = "full"
	// DateStyleLong writes the month's name: December 29, 2026.
	DateStyleLong DateStyle = "long"
	// DateStyleMedium abbreviates the month: Dec 29, 2026.
	DateStyleMedium DateStyle = "medium"
	// DateStyleShort writes the date in figures: 12/29/26.
	DateStyleShort DateStyle = "short"
	// DateStyleNone writes no date, for a time alone.
	DateStyleNone DateStyle = "none"
)

// TimeStyle is how much of the time of day is written.
type TimeStyle string

const (
	// TimeStyleNone writes no time. It is the default.
	TimeStyleNone TimeStyle = "none"
	// TimeStyleShort writes hours and minutes: 3:04 PM.
	TimeStyleShort TimeStyle = "short"
	// TimeStyleMedium adds seconds: 3:04:05 PM.
	TimeStyleMedium TimeStyle = "medium"
	// TimeStyleLong adds the time zone: 3:04:05 PM UTC.
	TimeStyleLong TimeStyle = "long"
)

// Numeric is whether a relative time may use words for nearby times.
type Numeric string

const (
	// NumericAuto writes "yesterday" or "next week" where the locale has
	// a word for them. It is the default.
	NumericAuto Numeric = "auto"
	// NumericAlways always writes a number: "1 day ago", "in 1 week".
	NumericAlways Numeric = "always"
)
