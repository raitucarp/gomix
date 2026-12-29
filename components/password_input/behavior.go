package password_input

import "embed"

//go:embed scripts
var scripts embed.FS

func init() { RegisterScripts("password-input", scripts) }

// passwordInputData is the data object of scripts/gomixPasswordInput.js.
const passwordInputData ScriptData = "gomixPasswordInput"

// Its bind objects, one per part.
const (
	inputBinding        ScriptBinding = "input"
	toggleBinding       ScriptBinding = "toggle"
	showGlyphBinding    ScriptBinding = "showGlyph"
	hideGlyphBinding    ScriptBinding = "hideGlyph"
	strengthBinding     ScriptBinding = "strength"
	meterBinding        ScriptBinding = "meter"
	strengthTextBinding ScriptBinding = "strengthText"
)

// options is the options object gomixPasswordInput takes.
type options struct {
	Visible bool     `json:"visible,omitempty"`
	Labels  []string `json:"labels,omitempty"`
}
