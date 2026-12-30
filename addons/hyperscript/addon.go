package hyperscript

import (
	"fmt"

	"github.com/raitucarp/gomix"
)

// AddonName is the name the addon records on the app.
const AddonName = "hyperscript"

// cdnUrl is where a release of hyperscript is loaded from, by version.
const cdnUrl = "https://cdn.jsdelivr.net/npm/hyperscript.org@%s/dist/_hyperscript.min.js"

// Addon loads the given release of hyperscript, such as "0.9.14", on every
// page. hyperscript reads the scripts of elements already on the page
// when it loads, and of elements added later.
func Addon(version string) gomix.AppParam {
	return func(app *gomix.Application) (scope gomix.Scope, fn func(params ...any)) {
		return gomix.WebScope, func(params ...any) {
			app.InstallAddon(AddonName)
			app.Apply(scope, gomix.Scripts(fmt.Sprintf(cdnUrl, version)))
		}
	}
}
