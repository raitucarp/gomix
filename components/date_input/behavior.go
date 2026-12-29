package dateinput

// dateInputData is the segmented date input's behaviour, defined in
// scripts/gomixDateInput.js.
const dateInputData RegisteredData = "gomixDateInput"

// The bind objects gomixDateInput defines for the parts.
const (
	rootBinding        RegisteredBinding = "root"
	segmentBinding     RegisteredBinding = "segment"
	hiddenInputBinding RegisteredBinding = "hiddenInput"
)

// engineOptions is the options object gomixDateInput takes.
type engineOptions struct {
	Value        string            `json:"value,omitempty"`
	Min          string            `json:"min,omitempty"`
	Max          string            `json:"max,omitempty"`
	Placeholders map[string]string `json:"placeholders"`
}
