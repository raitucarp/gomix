package datepicker

// datePickerData is the date picker's behaviour, defined in
// scripts/gomixDatePicker.js. It coordinates the date inputs' and the
// calendar's own behaviours.
const datePickerData RegisteredData = "gomixDatePicker"

// The bind objects gomixDatePicker defines for the parts.
const (
	rootBinding        RegisteredBinding = "root"
	contentBinding     RegisteredBinding = "content"
	presetBinding      RegisteredBinding = "preset"
	hiddenInputBinding RegisteredBinding = "hiddenInput"
)

// engineOptions is the options object gomixDatePicker takes.
type engineOptions struct {
	Range bool `json:"range,omitempty"`
	Value any  `json:"value,omitempty"`
}
