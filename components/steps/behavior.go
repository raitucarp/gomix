package steps

import (
	"embed"
	"github.com/raitucarp/gomix/components/internal/behavior"
)

//go:embed scripts
var scripts embed.FS

func init() { behavior.RegisterScripts("steps", scripts) }

// stepsData is the data object of scripts/gomixSteps.js, on the root.
const stepsData behavior.ScriptData = "gomixSteps"

// The bind objects of gomixSteps.
const (
	stateBinding            behavior.ScriptBinding = "stepState"
	triggerBinding          behavior.ScriptBinding = "trigger"
	contentBinding          behavior.ScriptBinding = "content"
	completedContentBinding behavior.ScriptBinding = "completedContent"
	previousBinding         behavior.ScriptBinding = "previous"
	nextBinding             behavior.ScriptBinding = "next"
)

// stepsOptions is the options object gomixSteps takes.
type stepsOptions struct {
	Step  int `json:"step"`
	Count int `json:"count"`
}
