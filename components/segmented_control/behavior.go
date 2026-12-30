package segmented_control

import "embed"

//go:embed scripts
var scripts embed.FS

func init() { RegisterScripts("segmented-control", scripts) }

// segmentedControlData is the data object of
// scripts/gomixSegmentedControl.js.
const segmentedControlData ScriptData = "gomixSegmentedControl"

// indicatorBinding is its bind object for the sliding highlight.
const indicatorBinding ScriptBinding = "indicator"
