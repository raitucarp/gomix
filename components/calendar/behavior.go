package calendar

import (
	"github.com/raitucarp/gomix/components/internal/behavior"
	"time"
)

// calendarData is the calendar's behaviour, defined in
// scripts/gomixCalendar.js.
const calendarData behavior.ScriptData = "gomixCalendar"

// The bind objects gomixCalendar defines for the parts.
const (
	rootBinding         behavior.ScriptBinding = "root"
	previousBinding     behavior.ScriptBinding = "previous"
	nextBinding         behavior.ScriptBinding = "next"
	headingBinding      behavior.ScriptBinding = "heading"
	cellBinding         behavior.ScriptBinding = "cell"
	dayBinding          behavior.ScriptBinding = "day"
	hiddenInputsBinding behavior.ScriptBinding = "hiddenInputs"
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
	MonthsInDates    [12]string     `json:"monthsInDates"`
	Weekdays         [7]string      `json:"weekdays"`
	MonthPattern     string         `json:"monthPattern"`
	DayPattern       string         `json:"dayPattern"`
	Digits           string         `json:"digits"`
	Min              string         `json:"min,omitempty"`
	Max              string         `json:"max,omitempty"`
	DisabledDates    []string       `json:"disabledDates,omitempty"`
	DisabledWeekdays []time.Weekday `json:"disabledWeekdays,omitempty"`
}
