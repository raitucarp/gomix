package motion

import (
	_ "embed"
	"sync"

	"github.com/raitucarp/gomix"
	"github.com/raitucarp/gomix/components"
)

// AddonName is the name the addon installs under.
const AddonName = "Motion"

// script starts entrances and follows the pointer.
//
//go:embed motion.js
var script string

// registered keeps the stylesheet from being registered twice.
var registered sync.Once

// Addon adds the motion script to every page and the motion stylesheet to
// the pages that use an effect.
func Addon() gomix.AppParam {
	return func(app *gomix.Application) (scope gomix.Scope, fn func(params ...any)) {
		return gomix.WebScope, func(params ...any) {
			app.InstallAddon(AddonName)
			app.Apply(scope, gomix.JavaScripts(script))
			registered.Do(func() { components.RegisterPageStyler(motionStyles) })
		}
	}
}
