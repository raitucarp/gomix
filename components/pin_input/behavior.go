package pin_input

import "embed"

//go:embed scripts
var scripts embed.FS

func init() { RegisterScripts("pin-input", scripts) }

// pinInputData is the data object of scripts/gomixPinInput.js.
const pinInputData ScriptData = "gomixPinInput"

// cellBinding is its bind object for each cell.
const cellBinding ScriptBinding = "cell"

// options is the options object gomixPinInput takes.
type options struct {
	Type       Type `json:"type"`
	AutoSubmit bool `json:"autoSubmit,omitempty"`
}
