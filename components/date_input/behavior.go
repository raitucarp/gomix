package dateinput

import "github.com/raitucarp/gomix/components/internal/behavior"

// dateInputData is the segmented date input's behaviour, defined in
// scripts/gomixDateInput.js.
const dateInputData behavior.ScriptData = "gomixDateInput"

// The bind objects gomixDateInput defines for the parts.
const (
	rootBinding        behavior.ScriptBinding = "root"
	segmentBinding     behavior.ScriptBinding = "segment"
	hiddenInputBinding behavior.ScriptBinding = "hiddenInput"
)

// emptyMessage is what an empty segment announces, said by the script
// once the user empties a segment.
const emptyMessage behavior.ScriptMessage = "empty"

// engineOptions is the options object gomixDateInput takes.
type engineOptions struct {
	Value        string            `json:"value,omitempty"`
	Min          string            `json:"min,omitempty"`
	Max          string            `json:"max,omitempty"`
	Placeholders map[string]string `json:"placeholders"`
}
