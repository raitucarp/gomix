package datepicker

// datePickerData is the date picker's behaviour, defined in
// scripts/gomixDatePicker.js. It coordinates the date inputs' and the
// calendar's own behaviours.
const datePickerData ScriptData = "gomixDatePicker"

// The bind objects gomixDatePicker defines for the parts.
const (
	rootBinding        ScriptBinding = "root"
	contentBinding     ScriptBinding = "content"
	presetBinding      ScriptBinding = "preset"
	hiddenInputBinding ScriptBinding = "hiddenInput"
)

// engineOptions is the options object gomixDatePicker takes.
type engineOptions struct {
	Range bool `json:"range,omitempty"`
	Value any  `json:"value,omitempty"`
}
