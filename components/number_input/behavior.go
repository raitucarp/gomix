package number_input

import (
	"embed"
	"github.com/raitucarp/gomix/components/internal/behavior"
)

//go:embed scripts
var scripts embed.FS

func init() { behavior.RegisterScripts("number-input", scripts) }

// numberInputData is the data object of scripts/gomixNumberInput.js.
const numberInputData behavior.ScriptData = "gomixNumberInput"

// Its bind objects, one per part.
const (
	inputBinding     behavior.ScriptBinding = "input"
	incrementBinding behavior.ScriptBinding = "increment"
	decrementBinding behavior.ScriptBinding = "decrement"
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
