package number_input

import "embed"

//go:embed scripts
var scripts embed.FS

func init() { RegisterScripts("number-input", scripts) }

// numberInputData is the data object of scripts/gomixNumberInput.js.
const numberInputData ScriptData = "gomixNumberInput"

// Its bind objects, one per part.
const (
	inputBinding     ScriptBinding = "input"
	incrementBinding ScriptBinding = "increment"
	decrementBinding ScriptBinding = "decrement"
)

// options is the options object gomixNumberInput takes.
type options struct {
	Minimum   *float64 `json:"min,omitempty"`
	Maximum   *float64 `json:"max,omitempty"`
	Step      float64  `json:"step,omitempty"`
	LargeStep float64  `json:"largeStep,omitempty"`
	Format    *format  `json:"format,omitempty"`
	Locale    string   `json:"locale,omitempty"`
}
