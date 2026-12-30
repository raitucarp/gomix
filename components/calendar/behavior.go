package calendar

import "time"

// calendarData is the calendar's behaviour, defined in
// scripts/gomixCalendar.js.
const calendarData ScriptData = "gomixCalendar"

// The bind objects gomixCalendar defines for the parts.
const (
	rootBinding         ScriptBinding = "root"
	previousBinding     ScriptBinding = "previous"
	nextBinding         ScriptBinding = "next"
	headingBinding      ScriptBinding = "heading"
	cellBinding         ScriptBinding = "cell"
	dayBinding          ScriptBinding = "day"
	hiddenInputsBinding ScriptBinding = "hiddenInputs"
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
