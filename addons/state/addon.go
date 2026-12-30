package state

import (
	_ "embed"

	"github.com/raitucarp/gomix"
	"github.com/raitucarp/gomix/addons/hyperscript"
)

// AddonName is the name the addon records on the app.
const AddonName = "State"

// navigated starts the reactions of content the router swaps in.
//
//go:embed navigated.js
var navigated string

// Addon loads hyperscript, which runs the reactions, unless the app loads
// it already, and starts the reactions of content the router swaps in.
func Addon() gomix.AppParam {
	return func(app *gomix.Application) (scope gomix.Scope, fn func(params ...any)) {
		return gomix.WebScope, func(params ...any) {
			if app.IsAddonActivated(AddonName) {
				return
			}
			app.InstallAddon(AddonName)
			if !app.IsAddonActivated(hyperscript.AddonName) {
				app.Apply(scope, hyperscript.Addon())
			}
			app.Apply(scope, gomix.JavaScripts(navigated))
		}
	}
}
