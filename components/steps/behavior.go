package steps

import "embed"

//go:embed scripts
var scripts embed.FS

func init() { RegisterScripts("steps", scripts) }

// stepsData is the data object of scripts/gomixSteps.js, on the root.
const stepsData ComponentData = "gomixSteps"

// The bind objects of gomixSteps.
const (
	stateBinding            ComponentBinding = "stepState"
	triggerBinding          ComponentBinding = "trigger"
	contentBinding          ComponentBinding = "content"
	completedContentBinding ComponentBinding = "completedContent"
	previousBinding         ComponentBinding = "previous"
	nextBinding             ComponentBinding = "next"
)

// stepsOptions is the options object gomixSteps takes.
type stepsOptions struct {
	Step  int `json:"step"`
	Count int `json:"count"`
}
