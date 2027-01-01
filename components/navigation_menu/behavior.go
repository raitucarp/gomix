package navigationmenu

import (
	"embed"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"time"
)

//go:embed scripts
var scripts embed.FS

func init() { behavior.RegisterScripts("navigation-menu", scripts) }

// menuData is the data object of scripts/gomixNavigationMenu.js, on the
// root.
const menuData behavior.ScriptData = "gomixNavigationMenu"

// The bind objects of gomixNavigationMenu.
const (
	triggerBinding  behavior.ScriptBinding = "trigger"
	contentBinding  behavior.ScriptBinding = "content"
	viewportBinding behavior.ScriptBinding = "viewport"
)

// menuOptions is the options object gomixNavigationMenu takes.
type menuOptions struct {
	// OpenDelay and CloseDelay are how long the pointer rests on, or away
	// from, an entry before its panel opens or closes, in milliseconds.
	OpenDelay  int64 `json:"openDelay"`
	CloseDelay int64 `json:"closeDelay"`
	// Hover opens the panels when the pointer rests on their trigger.
	Hover    bool `json:"hover"`
	Viewport bool `json:"viewport,omitempty"`
}

// The default delays before a panel opens or closes on hover.
const (
	defaultOpenDelay  = 200 * time.Millisecond
	defaultCloseDelay = 300 * time.Millisecond
)
