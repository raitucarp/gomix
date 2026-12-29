package tour

import "embed"

//go:embed scripts
var scripts embed.FS

func init() { RegisterScripts("tour", scripts) }

// tourData is the data object of scripts/gomixTour.js, on the root.
const tourData ComponentData = "gomixTour"

// The bind objects of gomixTour.
const (
	contentBinding  ComponentBinding = "step"
	previousBinding ComponentBinding = "previous"
	nextBinding     ComponentBinding = "next"
	closeBinding    ComponentBinding = "close"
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
