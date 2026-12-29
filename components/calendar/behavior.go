package calendar

import "time"

// calendarData is the calendar's behaviour, defined in
// scripts/gomixCalendar.js.
const calendarData RegisteredData = "gomixCalendar"

// The bind objects gomixCalendar defines for the parts.
const (
	rootBinding         RegisteredBinding = "root"
	previousBinding     RegisteredBinding = "previous"
	nextBinding         RegisteredBinding = "next"
	headingBinding      RegisteredBinding = "heading"
	cellBinding         RegisteredBinding = "cell"
	dayBinding          RegisteredBinding = "day"
	hiddenInputsBinding RegisteredBinding = "hiddenInputs"
)

// engineOptions is the options object gomixCalendar takes. Dates are ISO
// strings and weekdays count from Sunday, as in Go's time package.
type engineOptions struct {
	Range            bool           `json:"range,omitempty"`
	Value            any            `json:"value,omitempty"`
	Month            string         `json:"month"`
	Focused          string         `json:"focused"`
	Today            string         `json:"today"`
	FirstDay         time.Weekday   `json:"firstDay"`
	Months           [12]string     `json:"months"`
	Weekdays         [7]string      `json:"weekdays"`
	Min              string         `json:"min,omitempty"`
	Max              string         `json:"max,omitempty"`
	DisabledDates    []string       `json:"disabledDates,omitempty"`
	DisabledWeekdays []time.Weekday `json:"disabledWeekdays,omitempty"`
}
