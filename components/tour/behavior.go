package tour

import (
	"embed"
	"github.com/raitucarp/gomix/components/internal/behavior"
)

//go:embed scripts
var scripts embed.FS

func init() { behavior.RegisterScripts("tour", scripts) }

// tourData is the data object of scripts/gomixTour.js, on the root.
const tourData behavior.ScriptData = "gomixTour"

// The bind objects of gomixTour.
const (
	contentBinding  behavior.ScriptBinding = "step"
	previousBinding behavior.ScriptBinding = "previous"
	nextBinding     behavior.ScriptBinding = "next"
	closeBinding    behavior.ScriptBinding = "close"
)

// startCommand is the custom command a Trigger sends the tour.
const startCommand = "--start"

// tourOptions is the options object gomixTour takes.
type tourOptions struct {
	Steps      []stepOptions `json:"steps"`
	StorageKey string        `json:"storageKey,omitempty"`
	AutoStart  bool          `json:"autoStart,omitempty"`
}

// stepOptions is one step in tourOptions.
type stepOptions struct {
	Target    string    `json:"target,omitempty"`
	Placement Placement `json:"placement"`
}
