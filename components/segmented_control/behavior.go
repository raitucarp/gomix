package segmented_control

import (
	"embed"
	"github.com/raitucarp/gomix/components/internal/behavior"
)

//go:embed scripts
var scripts embed.FS

func init() { behavior.RegisterScripts("segmented-control", scripts) }

// segmentedControlData is the data object of
// scripts/gomixSegmentedControl.js.
const segmentedControlData behavior.ScriptData = "gomixSegmentedControl"

// indicatorBinding is its bind object for the sliding highlight.
const indicatorBinding behavior.ScriptBinding = "indicator"
