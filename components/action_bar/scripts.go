package action_bar

import (
	"embed"
	"github.com/raitucarp/gomix/components/internal/behavior"
)

// scripts holds the action bar behaviour, gomixActionBar.
//
//go:embed scripts
var scripts embed.FS

func init() {
	behavior.RegisterScripts("action-bar", scripts)
}

// actionBarData names the action bar behaviour, defined in
// scripts/gomixActionBar.js.
const actionBarData = "gomixActionBar"

// actionBarOptions are the options of the action bar behaviour.
type actionBarOptions struct {
	// Selection is the name of the checkboxes the bar follows.
	Selection string `json:"selection,omitempty"`
	// Open shows the bar when the page loads.
	Open bool `json:"open,omitempty"`
}
