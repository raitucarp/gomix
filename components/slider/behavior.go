package slider

import (
	"embed"
	"github.com/raitucarp/gomix/components/internal/behavior"
)

//go:embed scripts
var scripts embed.FS

func init() { behavior.RegisterScripts("slider", scripts) }

// sliderData is the data object of scripts/gomixSlider.js.
const sliderData behavior.ScriptData = "gomixSlider"

// Its bind objects, one per part.
const (
	controlBinding   behavior.ScriptBinding = "control"
	inputBinding     behavior.ScriptBinding = "input"
	trackBinding     behavior.ScriptBinding = "track"
	rangeBinding     behavior.ScriptBinding = "range"
	thumbBinding     behavior.ScriptBinding = "thumb"
	valueTextBinding behavior.ScriptBinding = "valueText"
)

// options is the options object gomixSlider takes.
type options struct {
	Minimum             float64              `json:"min"`
	Maximum             float64              `json:"max"`
	Step                float64              `json:"step"`
	LargeStep           float64              `json:"largeStep,omitempty"`
	MinimumStepsBetween int                  `json:"minStepsBetween,omitempty"`
	Orientation         behavior.Orientation `json:"orientation"`
}
