package highlight

import (
	_ "embed"
	"sync"

	"github.com/raitucarp/gomix"
	"github.com/raitucarp/gomix/components"
)

// AddonName is the name the addon installs under.
const AddonName = "Syntax highlighting"

// installed holds the settings of the last installed addon. Pages render
// with them: one process highlights one way.
var installed struct {
	sync.RWMutex
	settings settings
	once     sync.Once
}

// Addon highlights the code blocks of every page.
func Addon(options ...Option) gomix.AppParam {
	return func(app *gomix.Application) (scope gomix.Scope, fn func(params ...any)) {
		return gomix.WebScope, func(params ...any) {
			app.InstallAddon(AddonName)
			chosen := defaults()
			for _, option := range options {
				option(&chosen)
			}
			installed.Lock()
			installed.settings = chosen
			installed.Unlock()
			installed.once.Do(func() { components.RegisterPageStyler(highlightPage) })
		}
	}
}

// current returns the settings pages render with.
func current() settings {
	installed.RLock()
	defer installed.RUnlock()
	return installed.settings
}
