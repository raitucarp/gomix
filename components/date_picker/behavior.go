package datepicker

import "github.com/raitucarp/gomix/components/internal/behavior"

// datePickerData is the date picker's behaviour, defined in
// scripts/gomixDatePicker.js. It coordinates the date inputs' and the
// calendar's own behaviours.
const datePickerData behavior.ScriptData = "gomixDatePicker"

// The bind objects gomixDatePicker defines for the parts.
const (
	rootBinding        behavior.ScriptBinding = "root"
	contentBinding     behavior.ScriptBinding = "content"
	presetBinding      behavior.ScriptBinding = "preset"
	hiddenInputBinding behavior.ScriptBinding = "hiddenInput"
)

// engineOptions is the options object gomixDatePicker takes.
type engineOptions struct {
	Range bool `json:"range,omitempty"`
	Value any  `json:"value,omitempty"`
}
