package steps

import "embed"

//go:embed scripts
var scripts embed.FS

func init() { RegisterScripts("steps", scripts) }

// stepsData is the data object of scripts/gomixSteps.js, on the root.
const stepsData ScriptData = "gomixSteps"

// The bind objects of gomixSteps.
const (
	stateBinding            ScriptBinding = "stepState"
	triggerBinding          ScriptBinding = "trigger"
	contentBinding          ScriptBinding = "content"
	completedContentBinding ScriptBinding = "completedContent"
	previousBinding         ScriptBinding = "previous"
	nextBinding             ScriptBinding = "next"
)

// stepsOptions is the options object gomixSteps takes.
type stepsOptions struct {
	Step  int `json:"step"`
	Count int `json:"count"`
}
