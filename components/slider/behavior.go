package slider

import "embed"

//go:embed scripts
var scripts embed.FS

func init() { RegisterScripts("slider", scripts) }

// sliderData is the data object of scripts/gomixSlider.js.
const sliderData ScriptData = "gomixSlider"

// Its bind objects, one per part.
const (
	controlBinding   ScriptBinding = "control"
	inputBinding     ScriptBinding = "input"
	trackBinding     ScriptBinding = "track"
	rangeBinding     ScriptBinding = "range"
	thumbBinding     ScriptBinding = "thumb"
	valueTextBinding ScriptBinding = "valueText"
)

// options is the options object gomixSlider takes.
type options struct {
	Minimum             float64     `json:"min"`
	Maximum             float64     `json:"max"`
	Step                float64     `json:"step"`
	LargeStep           float64     `json:"largeStep,omitempty"`
	MinimumStepsBetween int         `json:"minStepsBetween,omitempty"`
	Orientation         Orientation `json:"orientation"`
	Labels              []string    `json:"labels"`
}
