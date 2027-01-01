package pin_input

import (
	"embed"
	"github.com/raitucarp/gomix/components/internal/behavior"
)

//go:embed scripts
var scripts embed.FS

func init() { behavior.RegisterScripts("pin-input", scripts) }

// pinInputData is the data object of scripts/gomixPinInput.js.
const pinInputData behavior.ScriptData = "gomixPinInput"

// cellBinding is its bind object for each cell.
const cellBinding behavior.ScriptBinding = "cell"

// options is the options object gomixPinInput takes.
type options struct {
	Type       Type `json:"type"`
	AutoSubmit bool `json:"autoSubmit,omitempty"`
}
