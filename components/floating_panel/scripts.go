package floating_panel

import (
	"embed"
	"github.com/raitucarp/gomix/components/internal/behavior"
)

// scripts holds the floating panel behaviour, gomixFloatingPanel.
//
//go:embed scripts
var scripts embed.FS

func init() {
	behavior.RegisterScripts("floating-panel", scripts)
}

// floatingPanelData names the floating panel behaviour, defined in
// scripts/gomixFloatingPanel.js.
const floatingPanelData = "gomixFloatingPanel"

// panelOptions are the options of the floating panel behaviour. Sizes and
// positions are in CSS pixels; a zero position centres the panel.
type panelOptions struct {
	Width         int  `json:"width"`
	Height        int  `json:"height"`
	X             int  `json:"x,omitempty"`
	Y             int  `json:"y,omitempty"`
	MinimumWidth  int  `json:"minimumWidth"`
	MinimumHeight int  `json:"minimumHeight"`
	DisableDrag   bool `json:"disableDrag,omitempty"`
	DisableResize bool `json:"disableResize,omitempty"`
	KeepOnEscape  bool `json:"keepOnEscape,omitempty"`
	DefaultOpen   bool `json:"open,omitempty"`
}
